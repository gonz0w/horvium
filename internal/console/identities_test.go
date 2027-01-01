// SPDX-License-Identifier: BSD-3-Clause
package console

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/admin"
	"github.com/gonz0w/horvium/internal/observation"
	"github.com/gonz0w/horvium/internal/sharing"
)

func identityFixture(t *testing.T, unavailable bool) (http.Handler, *observation.Manager) {
	t.Helper()
	return identityFixtureConfig(t, unavailable, observation.DefaultConfig())
}

func identityFixtureConfig(t *testing.T, unavailable bool, config observation.Config) (http.Handler, *observation.Manager) {
	t.Helper()
	return identityFixtureSource(t, unavailable, config, fixtureSource{})
}

func identityFixtureSource(t *testing.T, unavailable bool, config observation.Config, source observation.Source, extraCandidates ...string) (http.Handler, *observation.Manager) {
	t.Helper()
	return identityFixtureMounts(t, unavailable, config, source, []observation.MountRecord{{Type: "zfs", Source: "vault/photos", Path: "/vault/photos"}}, extraCandidates...)
}

func identityFixtureMounts(t *testing.T, unavailable bool, config observation.Config, source observation.Source, records []observation.MountRecord, extraCandidates ...string) (http.Handler, *observation.Manager) {
	t.Helper()
	collect := func(context.Context) (sharing.LocalDirectory, error) {
		if unavailable {
			return sharing.LocalDirectory{}, errors.New("fixture identity unavailable")
		}
		dir := sharing.LocalDirectory{
			Users:  []sharing.LocalUser{{Name: "reader", UID: 1001, PrimaryGID: 2001, PrimaryGroup: "files", Supplementary: []string{"archive"}, Candidates: []string{"files"}, Pending: []string{"Effective NSS lookup remains unverified", "Samba credential remains unverified", "ACL remains unverified"}, NoLogin: true}, {Name: "operator", UID: 1002, PrimaryGID: 2002, PrimaryGroup: "wheel", Blockers: []string{"The account permits an interactive login"}}},
			Groups: []sharing.LocalGroup{{Name: "files", GID: 2001, PrimaryMembers: []string{"reader"}}, {Name: "archive", GID: 2003, SupplementaryMembers: []string{"reader"}}},
		}
		for i, name := range extraCandidates {
			dir.Users[0].Candidates = append(dir.Users[0].Candidates, name)
			dir.Groups = append(dir.Groups, sharing.LocalGroup{Name: name, GID: uint32(3000 + i), SupplementaryMembers: []string{"reader"}})
		}
		return dir, nil
	}
	return identityFixtureCollector(t, config, source, records, collect)
}

func identityFixtureCollector(t *testing.T, config observation.Config, source observation.Source, records []observation.MountRecord, collect func(context.Context) (sharing.LocalDirectory, error)) (http.Handler, *observation.Manager) {
	t.Helper()
	m, err := observation.NewWithSharing(config, source, nil, collect, func(context.Context) (observation.MountTable, error) {
		return observation.MountTable{StateDirectory: "/var/db/horvium", HelperSocket: "/var/run/h.sock", Records: records}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); _ = m.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	for deadline := time.Now().Add(time.Second); m.State().CurrentID == ""; {
		if time.Now().After(deadline) {
			t.Fatal("fixture collection")
		}
		time.Sleep(time.Millisecond)
	}
	a := admin.NewAuth(sha256.Sum256([]byte(strings.Repeat("a", 64))))
	t.Cleanup(a.Close)
	h, err := New(fixtureConfig("127.0.0.1:8088"), a, m)
	if err != nil {
		t.Fatal(err)
	}
	return h, m
}

func TestIdentityConsoleDiscovery(t *testing.T) {
	h, m := identityFixture(t, false)
	for _, path := range []string{"/users", "/groups"} {
		w := serve(h, req("GET", path, ""))
		if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login" {
			t.Fatal("identity page authentication", path, w.Code)
		}
	}
	for _, path := range []string{"/api/users", "/api/groups"} {
		if w := serve(h, req("GET", path, "")); w.Code != http.StatusUnauthorized {
			t.Fatal("identity API authentication", path, w.Code)
		}
	}
	cookie, csrf := login(t, h)
	id := m.State().CurrentID
	q := url.Values{"generation": {id}, "filter": {"reader"}, "sort": {"uid"}, "limit": {"1"}, "selected": {"reader"}}
	r := req("GET", "/users?"+q.Encode(), "")
	r.AddCookie(cookie)
	w := serve(h, r)
	for _, want := range []string{id, "reader", "1001", "files", "archive", "Local identity checks", "Effective NSS lookup remains unverified", "Samba credential remains unverified", "ACL remains unverified", "Candidate dedicated groups"} {
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Fatal("user inspection missing", want, w.Code)
		}
	}
	if !strings.Contains(w.Body.String(), `aria-current="true"`) || strings.Contains(w.Body.String(), "Sharing ready") {
		t.Fatal("selection or unsupported sharing claim")
	}
	r.Header.Set("HX-Request", "true")
	fragment := serve(h, r)
	if fragment.Code != 200 || strings.Contains(fragment.Body.String(), "<!doctype") || !strings.Contains(fragment.Body.String(), `id="workspace"`) || !strings.Contains(fragment.Body.String(), "Candidate dedicated groups") {
		t.Fatal("identity fragment")
	}
	q.Del("selected")
	r = req("GET", "/api/users?"+q.Encode(), "")
	r.AddCookie(cookie)
	w = serve(h, r)
	var users observation.Page[sharing.LocalUser]
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &users) != nil || users.Generation != id || len(users.Rows) != 1 || users.Rows[0].Name != "reader" || users.Rows[0].Candidates[0] != "files" {
		t.Fatal("identity JSON parity")
	}
	q = url.Values{"generation": {id}, "sort": {"gid"}, "selected": {"files"}}
	r = req("GET", "/groups?"+q.Encode(), "")
	r.AddCookie(cookie)
	w = serve(h, r)
	for _, want := range []string{"files", "2001", "Primary members", "reader", "Supplementary members"} {
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Fatal("group inspection missing", want, w.Code)
		}
	}
	q.Del("selected")
	r = req("GET", "/api/groups?"+q.Encode(), "")
	r.AddCookie(cookie)
	w = serve(h, r)
	var groups observation.Page[observation.GroupRow]
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &groups) != nil || groups.Generation != id || len(groups.Rows) != 2 || groups.Rows[0].CandidateUser != "reader" || groups.Rows[1].CandidateUser != "" {
		t.Fatal("group JSON parity")
	}
	for _, path := range []string{"/users", "/groups"} {
		r = req("POST", "/refresh", url.Values{"csrf": {csrf}, "return": {path}}.Encode())
		r.AddCookie(cookie)
		r.Header.Set("HX-Request", "true")
		w = serve(h, r)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `href="`+path+`"`) {
			t.Fatal("identity refresh return", path, w.Code)
		}
	}
}

func TestIdentityConsoleUnavailableAndQueries(t *testing.T) {
	h, _ := identityFixture(t, true)
	cookie, _ := login(t, h)
	for _, path := range []string{"/users", "/groups", "/users?id=0", "/groups?id=0"} {
		r := req("GET", path, "")
		r.AddCookie(cookie)
		w := serve(h, r)
		if w.Code != 200 || !strings.Contains(w.Body.String(), "Resource count unavailable") || !strings.Contains(w.Body.String(), "This section is unavailable") || strings.Contains(w.Body.String(), "0 matching items") {
			t.Fatal("identity unavailable reported as empty", path, w.Code)
		}
	}
	h, _ = identityFixture(t, false)
	cookie, _ = login(t, h)
	for _, path := range []string{"/users?selected=missing", "/users?filter=operator&selected=reader", "/groups?sort=uid", "/api/users?limit=1&limit=2", "/api/groups?future=1", "/api/users?generation=expired"} {
		r := req("GET", path, "")
		r.AddCookie(cookie)
		w := serve(h, r)
		want := 400
		if strings.Contains(path, "expired") {
			want = 409
		}
		if w.Code != want {
			t.Fatal("identity query status", path, w.Code)
		}
	}
}

func TestIdentityConsoleStaleEligibility(t *testing.T) {
	config := observation.DefaultConfig()
	config.StaleAfter = time.Nanosecond
	h, m := identityFixtureConfig(t, false, config)
	cookie, _ := login(t, h)
	q := url.Values{"generation": {m.State().CurrentID}, "selected": {"reader"}}
	r := req("GET", "/users?"+q.Encode(), "")
	r.AddCookie(cookie)
	w := serve(h, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Local identity checks are stale") {
		t.Fatal("stale eligibility guidance")
	}
	r = req("GET", "/groups?generation="+m.State().CurrentID+"&exact=true&filter=files", "")
	r.AddCookie(cookie)
	w = serve(h, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Candidate file accounts are withheld") || strings.Contains(w.Body.String(), `href="/access-preview?`) {
		t.Fatal("stale exact lookup exposed candidates")
	}
	q.Del("selected")
	r = req("GET", "/api/users?"+q.Encode(), "")
	r.AddCookie(cookie)
	w = serve(h, r)
	var users observation.Page[sharing.LocalUser]
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &users) != nil || !users.Freshness.Stale {
		t.Fatal("stale identity JSON")
	}
	for _, user := range users.Rows {
		if len(user.Candidates) != 0 {
			t.Fatal("stale candidate exposed")
		}
	}
}

func TestIdentityCandidateDiscovery(t *testing.T) {
	h, m := identityFixture(t, false)
	cookie, _ := login(t, h)
	id := m.State().CurrentID
	for _, path := range []string{"/users", "/groups"} {
		r := req("GET", path+"?"+url.Values{"generation": {id}, "sort": {"candidates"}, "limit": {"1"}}.Encode(), "")
		r.AddCookie(cookie)
		w := serve(h, r)
		want := `id="row-reader"`
		if path == "/groups" {
			want = `id="row-files"`
		}
		if w.Code != 200 || !strings.Contains(w.Body.String(), `value="candidates" selected>Candidates first</option>`) || !strings.Contains(w.Body.String(), want) || !strings.Contains(w.Body.String(), "Next page") {
			t.Fatal("candidate discovery page", path, w.Code, w.Body.String())
		}
	}
	preview := accessPreviewURL(observation.AccessSelection{Generation: id, User: "reader", Group: "files"})
	for _, fragment := range []bool{false, true} {
		r := req("GET", "/groups?"+url.Values{"generation": {id}, "selected": {"files"}}.Encode(), "")
		r.AddCookie(cookie)
		if fragment {
			r.Header.Set("HX-Request", "true")
		}
		w := serve(h, r)
		body := w.Body.String()
		for _, want := range []string{"Candidate file account", "reader", `href="` + html.EscapeString(preview) + `"`, `hx-get="` + html.EscapeString(preview) + `"`} {
			if w.Code != 200 || !strings.Contains(body, want) {
				t.Fatal("group candidate preview missing", want, w.Code)
			}
		}
		if fragment && strings.Contains(body, "<!doctype") {
			t.Fatal("group candidate fragment returned full page")
		}
	}
	r := req("GET", preview, "")
	r.AddCookie(cookie)
	w := serve(h, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Choose dataset") || !strings.Contains(w.Body.String(), `name="user" value="reader"`) || !strings.Contains(w.Body.String(), `name="group" value="files"`) || !strings.Contains(w.Body.String(), id) {
		t.Fatal("group candidate did not reach the matching dataset picker", w.Code)
	}
	r = req("GET", "/groups?"+url.Values{"generation": {id}, "selected": {"archive"}}.Encode(), "")
	r.AddCookie(cookie)
	w = serve(h, r)
	if w.Code != 200 || strings.Contains(w.Body.String(), `href="/access-preview?`) || !strings.Contains(w.Body.String(), "No candidate file account observed") {
		t.Fatal("group outside user candidates exposed a preview", w.Code)
	}
	config := observation.DefaultConfig()
	config.StaleAfter = time.Nanosecond
	h, m = identityFixtureConfig(t, false, config)
	cookie, _ = login(t, h)
	r = req("GET", "/groups?"+url.Values{"generation": {m.State().CurrentID}, "sort": {"candidates"}, "selected": {"files"}}.Encode(), "")
	r.AddCookie(cookie)
	w = serve(h, r)
	if w.Code != 200 || strings.Contains(w.Body.String(), `href="/access-preview?`) || !strings.Contains(w.Body.String(), "Candidate file accounts are withheld") || !strings.Contains(w.Body.String(), "Refresh required") {
		t.Fatal("stale group candidate guidance", w.Code)
	}
}

func TestIdentityCandidateFilter(t *testing.T) {
	h, m := identityFixture(t, false)
	cookie, _ := login(t, h)
	for _, tc := range []struct{ path, name, other string }{{"/users", "reader", "operator"}, {"/groups", "files", "archive"}} {
		q := url.Values{"generation": {m.State().CurrentID}, "candidates": {"true"}, "limit": {"1"}, "sort": {"name"}, "descending": {"false"}, "offset": {"0"}, "filter": {""}}
		for _, fragment := range []bool{false, true} {
			get := func(path string, status int) string {
				t.Helper()
				r := req("GET", path, "")
				r.AddCookie(cookie)
				if fragment {
					r.Header.Set("HX-Request", "true")
				}
				w := serve(h, r)
				if w.Code != status {
					t.Fatalf("%s returned %d, want %d", path, w.Code, status)
				}
				return html.UnescapeString(w.Body.String())
			}
			body := get(tc.path+"?"+q.Encode(), 200)
			q.Set("selected", tc.name)
			detail := tc.path + "?" + q.Encode()
			if !strings.Contains(body, "1 matching item") || !strings.Contains(body, `name="candidates" value="true" checked`) || !strings.Contains(body, `href="`+detail+`" hx-get="`+detail+`"`) || strings.Contains(body, "Next page") {
				t.Fatal("candidate list, count or selection lost", tc.path)
			}
			if !strings.Contains(get(detail, 200), `href="/access-preview?`) {
				t.Fatal("candidate preview missing")
			}
			q.Del("selected")
			if !strings.Contains(get(tc.path+"?"+q.Encode()+"&selected="+tc.other, 400), "Invalid view options") {
				t.Fatal("excluded row selected")
			}
			if !strings.Contains(get(tc.path+"?candidates=true&filter="+tc.other, 200), "No matching candidates") {
				t.Fatal("empty candidate list")
			}
			for _, bad := range []string{tc.path + "?candidates=yes", tc.path + "?candidates=true&candidates=true", "/api" + tc.path + "?candidates=true", "/storage/pools?candidates=true"} {
				get(bad, 400)
			}
		}
	}
}

func TestIdentityCandidateFilterWithheld(t *testing.T) {
	for _, unavailable := range []bool{true, false} {
		config := observation.DefaultConfig()
		config.StaleAfter = time.Nanosecond
		h, _ := identityFixtureConfig(t, unavailable, config)
		cookie, _ := login(t, h)
		for _, path := range []string{"/users?candidates=true&selected=reader", "/groups?candidates=true&offset=1", "/users?id=1001&candidates=true", "/groups?id=2001&candidates=true"} {
			r := req("GET", path, "")
			r.AddCookie(cookie)
			w := serve(h, r)
			body := w.Body.String()
			if w.Code != 200 || !strings.Contains(body, "Candidate count unavailable") || strings.Contains(body, "matching items") || strings.Contains(body, `id="row-`) || strings.Contains(body, "Previous page") || strings.Contains(body, `href="/access-preview?`) {
				t.Fatal("candidate withholding or recovery", path, w.Code)
			}
		}
	}
}

func checkIdentityIDLink(t *testing.T, body, generation, path, id string) string {
	t.Helper()
	target := path + "?" + url.Values{"generation": {generation}, "id": {id}}.Encode()
	label := "Users with UID " + id
	if path == "/groups" {
		label = "Groups with GID " + id
	}
	link := `href="` + target + `" hx-get="` + target + `" hx-target="#workspace" hx-swap="outerHTML" hx-push-url="true">` + label + `</a>`
	if !strings.Contains(html.UnescapeString(body), link) {
		t.Fatal("missing same-observation ID link", label)
	}
	return target
}

func TestIdentityMembershipLinks(t *testing.T) {
	h, m := identityFixture(t, false)
	cookie, _ := login(t, h)
	id := m.State().CurrentID
	exact := func(path, name string) string {
		return path + "?" + url.Values{"generation": {id}, "exact": {"true"}, "filter": {name}}.Encode()
	}
	reader, files, archive := exact("/users", "reader"), exact("/groups", "files"), exact("/groups", "archive")
	for _, fragment := range []bool{false, true} {
		get := func(path string, status int) string {
			t.Helper()
			r := req("GET", path, "")
			r.AddCookie(cookie)
			if fragment {
				r.Header.Set("HX-Request", "true")
			}
			w := serve(h, r)
			if w.Code != status {
				t.Fatalf("%s returned %d, want %d", path, w.Code, status)
			}
			return html.UnescapeString(w.Body.String())
		}
		link := func(body, path string) {
			t.Helper()
			if !strings.Contains(body, `href="`+path+`" hx-get="`+path+`"`) {
				t.Fatal("missing membership link", path)
			}
		}
		user := get("/users?generation="+id+"&selected=reader&candidates=true", 200)
		link(user, files)
		link(user, archive)
		checkIdentityIDLink(t, user, id, "/users", "1001")
		checkIdentityIDLink(t, user, id, "/groups", "2001")
		for _, path := range []string{files, archive} {
			group := get(path, 200)
			link(group, reader)
			if !strings.Contains(group, `name="exact" value="true" checked`) || !strings.Contains(group, `aria-current="true"`) {
				t.Fatal("missing exact group selection")
			}
		}
		if !strings.Contains(get(reader+"&candidates=true", 200), "Candidate dedicated groups") {
			t.Fatal("exact user not selected")
		}
		all := get(exact("/users", ""), 200)
		if !strings.Contains(all, `id="row-operator"`) || !strings.Contains(all, `id="row-reader"`) {
			t.Fatal("blank name restricted the identity list")
		}
		if !strings.Contains(get(exact("/users", "operator"), 200), "The account permits an interactive login") {
			t.Fatal("blocked account unavailable for inspection")
		}
		preview := get(accessPreviewURL(observation.AccessSelection{Generation: id, User: "reader", Group: "files", Dataset: "vault/photos"}), 200)
		link(preview, reader)
		link(preview, files)
		checkIdentityIDLink(t, preview, id, "/users", "1001")
		checkIdentityIDLink(t, preview, id, "/groups", "2001")
		if strings.Count(preview, ">Groups with GID 2001</a>") != 1 {
			t.Fatal("identical primary and dedicated group lookup repeated")
		}
		for _, name := range []string{"read", "Reader", "missing"} {
			body := get(exact("/users", name), 200)
			if !strings.Contains(body, "No exact match") || strings.Contains(body, `id="row-reader"`) {
				t.Fatal("inexact user substituted", name)
			}
		}
		if !strings.Contains(get("/users?filter=read", 200), `id="row-reader"`) {
			t.Fatal("ordinary search changed")
		}
		for _, path := range []string{reader + "&exact=true", reader + "&selected=operator", "/groups?exact=no", "/api/users?exact=true", "/storage/datasets?exact=true"} {
			get(path, 400)
		}
	}
}

func TestIdentityNumericLookup(t *testing.T) {
	h, m := identityFixtureCollector(t, observation.DefaultConfig(), fixtureSource{}, nil, func(context.Context) (sharing.LocalDirectory, error) {
		return sharing.ParseLocalDirectory(
			"alpha:*:0:0::/root:/bin/sh\nbeta:*:0:0::/root:/bin/sh\nreader:*:1001:2001::/:/usr/sbin/nologin\n",
			"first:*:0:\nsecond:*:0:\nfiles:*:2001:\n")
	})
	cookie, _ := login(t, h)
	gen := m.State().CurrentID
	for _, fragment := range []bool{false, true} {
		get := func(target string, status int) string {
			t.Helper()
			r := req("GET", target, "")
			r.AddCookie(cookie)
			if fragment {
				r.Header.Set("HX-Request", "true")
			}
			w := serve(h, r)
			if w.Code != status || fragment && strings.Contains(w.Body.String(), "<!doctype") {
				t.Fatalf("%s returned %d, want %d", target, w.Code, status)
			}
			return html.UnescapeString(w.Body.String())
		}
		for _, tc := range []struct{ path, label, first, second, id, candidate string }{
			{"/users", "UID", "alpha", "beta", "1001", "reader"},
			{"/groups", "GID", "first", "second", "2001", "files"},
		} {
			q := url.Values{"generation": {gen}, "filter": {""}, "sort": {"name"}, "descending": {"false"}, "limit": {"1"}, "offset": {"0"}, "id": {"0"}}
			target := func() string { return tc.path + "?" + q.Encode() }
			body := get(target(), 200)
			if !strings.Contains(body, "Filter by "+tc.label) || !strings.Contains(body, `name="id" value="0"`) || !strings.Contains(body, "2 matching items") || !strings.Contains(body, `id="row-`+tc.first+`"`) || strings.Contains(body, `id="detail-title"`) {
				t.Fatal("numeric lookup lost duplicates or selected a record", tc.path)
			}
			q.Set("offset", "1")
			if !strings.Contains(body, `href="`+target()+`" hx-get="`+target()+`"`) {
				t.Fatal("lost ID on next page")
			}
			page := get(target(), 200)
			q.Set("selected", tc.second)
			detail := get(target(), 200)
			if !strings.Contains(page, `href="`+target()+`" hx-get="`+target()+`"`) || !strings.Contains(detail, `id="detail-title"`) {
				t.Fatal("lost ID on detail")
			}
			lookup := checkIdentityIDLink(t, detail, gen, tc.path, "0")
			all := get(lookup, 200)
			if !strings.Contains(all, `id="row-`+tc.first+`"`) || !strings.Contains(all, `id="row-`+tc.second+`"`) || strings.Contains(all, `id="detail-title"`) {
				t.Fatal("lookup lost duplicate records or selected one")
			}
			base := tc.path + "?generation=" + gen + "&id="
			single := get(base+tc.id, 200)
			if !strings.Contains(single, `id="row-`+tc.candidate+`"`) || strings.Contains(single, `id="detail-title"`) {
				t.Fatal("ID alone should list the single match without selecting it")
			}
			get(base+"0&selected="+tc.candidate, 400)
			if !strings.Contains(get(base+tc.id+"&candidates=true&exact=true&filter="+tc.candidate, 200), `href="/access-preview?`) {
				t.Fatal("combined lookup lost candidate")
			}
			for _, filter := range []string{"0&candidates=true", "0&filter=" + tc.candidate, "4294967294"} {
				miss := get(base+filter, 200)
				if filter != "4294967294" {
					checkIdentityIDLink(t, miss, gen, tc.path, "0")
				}
				if !strings.Contains(miss, "No matches on this page") {
					t.Fatal("expected no matches", filter)
				}
			}
			if !strings.Contains(get(base, 200), "3 matching items") {
				t.Fatal("blank ID restricted list")
			}
			for _, bad := range []string{"-1", "%2B1", "00", "1.5", "1e2", "4294967295", "4294967296", "1&id=1", "%201"} {
				get(base+bad, 400)
			}
			get("/api"+tc.path+"?id=0", 400)
		}
		get("/storage/datasets?id=0", 400)
		get("/access-preview?id=0", 400)
	}
}
