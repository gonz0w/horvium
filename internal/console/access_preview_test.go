// SPDX-License-Identifier: BSD-3-Clause
package console

import (
	"encoding/json"
	"html"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/observation"
)

func TestAccessPreviewJourney(t *testing.T) {
	h, m := identityFixture(t, false)
	for _, route := range []struct {
		path string
		want int
	}{{"/access-preview", 303}, {"/api/access-preview", 401}} {
		if w := serve(h, req("GET", route.path, "")); w.Code != route.want {
			t.Fatal("preview authentication", route.path, w.Code)
		}
	}
	cookie, _ := login(t, h)
	id := m.State().CurrentID
	r := req("GET", "/users?"+url.Values{"generation": {id}, "selected": {"reader"}}.Encode(), "")
	r.AddCookie(cookie)
	w := serve(h, r)
	selection := ""
	for _, match := range regexp.MustCompile(`href="(/access-preview\?[^"]+)"`).FindAllStringSubmatch(w.Body.String(), -1) {
		link, err := url.Parse(html.UnescapeString(match[1]))
		if err == nil && link.Query().Get("user") == "reader" && link.Query().Get("group") == "files" && link.Query().Get("generation") == id {
			selection = link.String()
		}
	}
	if w.Code != 200 || selection == "" {
		t.Fatal("missing candidate group preview link")
	}
	parsed, _ := url.Parse(selection)
	query := parsed.Query()
	query.Set("filter", "photos")
	query.Set("limit", "1")
	query.Set("sort", "name")
	r = req("GET", "/access-preview?"+query.Encode(), "")
	r.AddCookie(cookie)
	w = serve(h, r)
	for _, want := range []string{"Choose dataset", "vault/photos", `name="user" value="reader"`, `name="group" value="files"`, id} {
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Fatal("dataset picker missing", want, w.Code)
		}
	}
	if strings.Contains(w.Body.String(), "vault/&lt;img") {
		t.Fatal("dataset filter lost")
	}
	query = url.Values{"generation": {id}, "user": {"reader"}, "group": {"files"}, "dataset": {"vault/photos"}}
	r = req("GET", "/access-preview?"+query.Encode(), "")
	r.AddCookie(cookie)
	w = serve(h, r)
	for _, want := range []string{"Permission preview", "No access granted", "reader", "files", "vault/photos", "1001", "2001", "18446744073709551614", "Mount point", "/vault/photos", "Read-only mount", "Nested mounts", "Proposed permissions", "Required denials", "Blockers", "Still to verify"} {
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Fatal("permission preview missing", want, w.Code)
		}
	}
	if strings.Contains(w.Body.String(), ">Apply<") || strings.Contains(w.Body.String(), ">Grant access<") {
		t.Fatal("read-only preview offered a mutation")
	}
	r.Header.Set("HX-Request", "true")
	w = serve(h, r)
	if w.Code != 200 || strings.Contains(w.Body.String(), "<!doctype") || !strings.Contains(w.Body.String(), `id="workspace"`) {
		t.Fatal("preview progressive fragment")
	}
	r = req("GET", "/api/access-preview?"+query.Encode(), "")
	r.AddCookie(cookie)
	w = serve(h, r)
	var preview observation.AccessPreview
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &preview) != nil || preview.Generation != id || preview.User.Name != "reader" || preview.Group.Name != "files" || preview.Mount.State != "mounted" || preview.Mount.Path != "/vault/photos" || preview.Dataset.Name != "vault/photos" || len(preview.Allowed) == 0 || len(preview.Denied) == 0 || len(preview.Pending) == 0 {
		t.Fatal("preview JSON parity", w.Code)
	}
}

func TestAccessPreviewQueriesAndRecovery(t *testing.T) {
	h, m := identityFixture(t, false)
	cookie, _ := login(t, h)
	q := url.Values{"generation": {m.State().CurrentID}, "user": {"reader"}, "group": {"files"}, "dataset": {"vault/photos"}}
	for _, pair := range []struct {
		key, value string
	}{{"future", "yes"}, {"selected", "reader"}, {"user", "missing"}, {"dataset", "missing"}, {"group", "archive"}, {"filter", "photos"}, {"sort", "name"}, {"offset", "0"}, {"limit", "1"}, {"descending", "false"}} {
		changed, _ := url.ParseQuery(q.Encode())
		changed.Set(pair.key, pair.value)
		for _, path := range []string{"/access-preview", "/api/access-preview"} {
			r := req("GET", path+"?"+changed.Encode(), "")
			r.AddCookie(cookie)
			if w := serve(h, r); w.Code != 400 {
				t.Fatal("preview query accepted", path, pair.key, w.Code)
			}
		}
	}
	for _, missing := range []string{"generation", "user", "group", "dataset"} {
		changed, _ := url.ParseQuery(q.Encode())
		changed.Del(missing)
		r := req("GET", "/api/access-preview?"+changed.Encode(), "")
		r.AddCookie(cookie)
		if w := serve(h, r); w.Code != 400 {
			t.Fatal("API accepted missing selection", missing, w.Code)
		}
	}
	r := req("GET", "/api/access-preview?"+q.Encode()+"&user=reader", "")
	r.AddCookie(cookie)
	if w := serve(h, r); w.Code != 400 {
		t.Fatal("duplicate selection accepted", w.Code)
	}
	q.Set("generation", "expired")
	r = req("GET", "/access-preview?"+q.Encode(), "")
	r.AddCookie(cookie)
	w := serve(h, r)
	if w.Code != 409 || !strings.Contains(w.Body.String(), "Choose from the current Users observation") || !strings.Contains(w.Body.String(), `href="/users"`) || strings.Contains(w.Body.String(), "Proposed permissions") {
		t.Fatal("expired preview recovery", w.Code)
	}
	config := observation.DefaultConfig()
	config.StaleAfter = time.Nanosecond
	h, m = identityFixtureConfig(t, false, config)
	cookie, _ = login(t, h)
	q.Set("generation", m.State().CurrentID)
	r = req("GET", "/api/access-preview?"+q.Encode(), "")
	r.AddCookie(cookie)
	if w := serve(h, r); w.Code != 409 {
		t.Fatal("stale generation previewed", w.Code)
	}
}

func TestAccessPreviewDatasetPaging(t *testing.T) {
	h, m := identityFixture(t, false)
	cookie, _ := login(t, h)
	q := url.Values{"generation": {m.State().CurrentID}, "user": {"reader"}, "group": {"files"}, "limit": {"1"}, "sort": {"name"}}
	r := req("GET", "/access-preview?"+q.Encode(), "")
	r.AddCookie(cookie)
	w := serve(h, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Next page") || !strings.Contains(w.Body.String(), "&lt;img") || strings.Contains(w.Body.String(), "<img src=x") {
		t.Fatal("bounded escaped picker", w.Code)
	}
	for _, match := range regexp.MustCompile(`href="(/access-preview\?[^"]+)"`).FindAllStringSubmatch(w.Body.String(), -1) {
		link, err := url.Parse(html.UnescapeString(match[1]))
		if err != nil {
			t.Fatal(err)
		}
		values := link.Query()
		if values.Get("generation") != m.State().CurrentID || values.Get("user") != "reader" || values.Get("group") != "files" {
			t.Fatal("picker lost identity selection")
		}
	}
}
