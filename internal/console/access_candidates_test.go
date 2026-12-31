// SPDX-License-Identifier: BSD-3-Clause
package console

import (
	"html"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/observation"
)

func TestDatasetFirstPermissions(t *testing.T) {
	h, m := identityFixture(t, false)
	cookie, _ := login(t, h)
	id := m.State().CurrentID
	const guid = "18446744073709551614"
	for _, fragment := range []bool{false, true} {
		get := func(path string, status int) string {
			t.Helper()
			r := req("GET", path, "")
			r.AddCookie(cookie)
			if fragment {
				r.Header.Set("HX-Request", "true")
			}
			w := serve(h, r)
			if w.Code != status || fragment && strings.Contains(w.Body.String(), "<!doctype") {
				t.Fatalf("GET %s: status %d, fragment %t", path, w.Code, fragment)
			}
			return w.Body.String()
		}
		link := func(body, label string) string {
			t.Helper()
			matches := regexp.MustCompile(`<a [^>]*href="([^"]+)" hx-get="([^"]+)"[^>]*>` + regexp.QuoteMeta(label) + `</a>`).FindStringSubmatch(body)
			if len(matches) != 3 || matches[1] != matches[2] {
				t.Fatal("missing matching HTML and HTMX links", label)
			}
			return html.UnescapeString(matches[1])
		}
		detail := get("/storage/datasets?generation="+id+"&selected="+guid, 200)
		picker := link(detail, "Choose a sharing candidate")
		if picker != "/access-preview?dataset_guid="+guid+"&generation="+id {
			t.Fatal("lost dataset selection", picker)
		}
		body := get(picker, 200)
		for _, want := range []string{"vault/photos", guid, "reader", "files", "1001", "2001", "1–1 of 1", "Filter by user or group", "No access granted"} {
			if !strings.Contains(body, want) {
				t.Fatal("missing picker detail", want)
			}
		}
		if strings.Contains(body, "archive") || strings.Contains(body, ">operator<") {
			t.Fatal("noncandidate shown")
		}
		for _, filter := range []string{"read", "iles"} {
			results := get(picker+"&filter="+filter, 200)
			preview := link(results, "Preview permissions")
			if preview != accessPreviewURL(observation.AccessSelection{Generation: id, User: "reader", Group: "files", Dataset: "vault/photos"}) {
				t.Fatal("incorrect selection", preview)
			}
			chosen := get(preview, 200)
			if !strings.Contains(chosen, "/vault/photos") || link(chosen, "Choose another account") != picker {
				t.Fatal("lost selected dataset")
			}
		}
		empty := get(picker+"&filter="+url.QueryEscape("absent<&"), 200)
		if !strings.Contains(empty, "No matching candidates") || link(empty, "Clear filter") != picker {
			t.Fatal("empty search recovery")
		}
		for _, bad := range []string{picker + "&group=files", picker + "&offset=-1", picker + "&dataset_guid=21", picker + "&filter=a&filter=b", "/access-preview?dataset_guid=21", "/api" + picker} {
			get(bad, 400)
		}
		get(strings.Replace(picker, guid, "999", 1), 400)
		get(strings.Replace(picker, id, "expired", 1), 409)
	}
}

func TestDatasetFirstStale(t *testing.T) {
	config := observation.DefaultConfig()
	config.StaleAfter = time.Nanosecond
	h, m := identityFixtureConfig(t, false, config)
	cookie, _ := login(t, h)
	for _, item := range []struct {
		path string
		code int
	}{{"/storage/datasets?selected=21", 200}, {"/access-preview?dataset_guid=21&generation=" + m.State().CurrentID, 409}} {
		r := req("GET", item.path, "")
		r.AddCookie(cookie)
		w := serve(h, r)
		if w.Code != item.code || strings.Contains(w.Body.String(), "Choose a sharing candidate") || strings.Contains(w.Body.String(), "Preview permissions") || (item.code == 409 && !strings.Contains(w.Body.String(), "select the dataset again")) {
			t.Fatal("stale candidate navigation", w.Code)
		}
	}
}
