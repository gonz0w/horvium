// SPDX-License-Identifier: BSD-3-Clause
package console

import (
	"context"
	"encoding/json"
	"html"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/inventory"
	"github.com/gonz0w/horvium/internal/observation"
	"github.com/gonz0w/horvium/internal/sharing"
)

type recheckConsoleSource struct {
	mu      sync.Mutex
	changed bool
	reads   int
	update  func(*inventory.Snapshot)
}

func (s *recheckConsoleSource) Collect(context.Context, string) (inventory.Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reads++
	result := fixtureSnapshot()
	if s.reads > 1 {
		ds := &result.Datasets.Data[0]
		ds.Used, ds.Available, ds.Referenced = 124, 455, 790
		if s.update != nil {
			s.update(&result)
		}
	}
	if s.changed {
		result.Datasets.Data[0].GUID = "999"
		result.Datasets.Data = append(result.Datasets.Data, inventory.Dataset{Name: "vault/photos-old", GUID: "998"})
	}
	return result, nil
}

func refreshRecheckFixture(t *testing.T, m *observation.Manager, old string) {
	t.Helper()
	if err := m.Refresh(); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(time.Second); m.State().CurrentID == old; {
		if time.Now().After(deadline) {
			t.Fatal("refresh did not publish")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestAccessRecheckJourney(t *testing.T) {
	source := &recheckConsoleSource{}
	h, m := identityFixtureSource(t, false, observation.DefaultConfig(), source, "extra")
	for _, route := range []struct {
		path string
		want int
	}{{"/access-recheck", 303}, {"/api/access-recheck", 401}} {
		if w := serve(h, req("GET", route.path, "")); w.Code != route.want {
			t.Fatal("recheck authentication", route.path, w.Code)
		}
	}
	cookie, _ := login(t, h)
	original := m.State().CurrentID
	q := url.Values{"generation": {original}, "user": {"reader"}, "group": {"files"}, "dataset": {"vault/photos"}}
	r := req("GET", "/access-preview?"+q.Encode(), "")
	r.AddCookie(cookie)
	w := serve(h, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Recheck selection") || !strings.Contains(w.Body.String(), "/access-recheck?") {
		t.Fatal("missing recheck action", w.Code)
	}
	r = req("GET", "/access-recheck?"+q.Encode(), "")
	r.AddCookie(cookie)
	w = serve(h, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "No newer observation") || !strings.Contains(w.Body.String(), "Proposed permissions") || !strings.Contains(w.Body.String(), "No access granted") {
		t.Fatal("same generation recheck", w.Code)
	}
	checkFirstUse(t, w.Body.String(), "vault/photos", "/vault/photos", "files (GID 2001)", "Primary")
	checkIdentityIDLink(t, w.Body.String(), original, "/users", "1001")
	checkIdentityIDLink(t, w.Body.String(), original, "/groups", "2001")
	checkPreviewCapacity(t, w.Body.String(), "123 B", "456 B", "789 B")
	source.mu.Lock()
	reads := source.reads
	source.mu.Unlock()
	if reads != 1 {
		t.Fatal("recheck initiated collection")
	}
	refreshRecheckFixture(t, m, original)
	current := m.State().CurrentID
	for _, fragment := range []bool{false, true} {
		r = req("GET", "/access-recheck?"+q.Encode(), "")
		r.AddCookie(cookie)
		if fragment {
			r.Header.Set("HX-Request", "true")
		}
		w = serve(h, r)
		if strings.Contains(w.Body.String(), "Original identifiers") || w.Code != 200 || !strings.Contains(w.Body.String(), "Selection unchanged") || fragment && strings.Contains(w.Body.String(), "<!doctype") || !strings.Contains(w.Body.String(), `id="workspace"`) || !strings.Contains(w.Body.String(), "generation="+current) || !strings.Contains(w.Body.String(), "Proposed permissions") {
			t.Fatal("unchanged selection recheck", w.Code)
		}
		checkFirstUse(t, w.Body.String(), "vault/photos", "/vault/photos", "files (GID 2001)", "Primary")
		target := "/access-preview?dataset_guid=18446744073709551614&generation=" + current + "&uid=1001"
		if !strings.Contains(html.UnescapeString(w.Body.String()), `href="`+target+`" hx-get="`+target+`"`) || !strings.Contains(w.Body.String(), "Compare groups for this user") {
			t.Fatal("lost current group comparison")
		}
		checkIdentityIDLink(t, w.Body.String(), current, "/users", "1001")
		checkIdentityIDLink(t, w.Body.String(), current, "/groups", "2001")
		checkPoolSearch(t, h, cookie, fragment, w.Body.String(), current, "vault", "18446744073709551615")
		checkPreviewCapacity(t, w.Body.String(), "124 B", "455 B", "790 B")
		if !strings.Contains(w.Body.String(), "<dt>Candidate membership</dt><dd>Primary</dd>") ||
			!strings.Contains(html.UnescapeString(w.Body.String()), "/groups?exact=true&filter=files&generation="+current) {
			t.Fatal("unchanged preview lost current membership")
		}
	}
	r = req("GET", "/api/access-recheck?"+q.Encode(), "")
	r.AddCookie(cookie)
	w = serve(h, r)
	var result observation.AccessRecheck
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Selection.Generation != original || result.CurrentGeneration != current || result.Preview == nil || result.Preview.Generation != current || len(result.Changes) != 0 {
		t.Fatal("recheck JSON parity", w.Code)
	}
	source.mu.Lock()
	defer source.mu.Unlock()
	if source.reads != 2 {
		t.Fatal("pool search initiated collection", source.reads)
	}
}

func TestAccessRecheckChangedSelection(t *testing.T) {
	source := &recheckConsoleSource{}
	h, m := identityFixtureSource(t, false, observation.DefaultConfig(), source, "extra")
	cookie, _ := login(t, h)
	original := m.State().CurrentID
	q := url.Values{"generation": {original}, "user": {"reader"}, "group": {"files"}, "dataset": {"vault/photos"}}
	source.mu.Lock()
	source.changed = true
	source.mu.Unlock()
	refreshRecheckFixture(t, m, original)
	r := req("GET", "/access-recheck?"+q.Encode(), "")
	r.AddCookie(cookie)
	w := serve(h, r)
	for _, want := range []string{"Selection changed", "reader", "files", "vault/photos", original, "18446744073709551614", "999", "Before", "After", `href="/users"`} {
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Fatal("changed selection missing", want, w.Code)
		}
	}
	for _, forbidden := range []string{"Compare groups for this user", "Users with UID", "Groups with GID", "share-inspect", "first-use-title", "Search pools", "Proposed permissions", "Required denials", "<dt>Available</dt>", "<dt>Referenced</dt>", "Candidate membership", "Choose another dataset", `name="return" value="/access-recheck"`} {
		if strings.Contains(w.Body.String(), forbidden) {
			t.Fatal("changed selection retained preview", forbidden)
		}
	}
	r = req("GET", "/api/access-recheck?"+q.Encode(), "")
	r.AddCookie(cookie)
	w = serve(h, r)
	var result observation.AccessRecheck
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Preview != nil || len(result.Changes) == 0 || result.Changes[0].Field == "" {
		t.Fatal("changed result JSON", w.Code)
	}
}

func recheckGetter(t *testing.T, h http.Handler, cookie *http.Cookie, fragment bool) func(string) string {
	return func(path string) string {
		t.Helper()
		r := req("GET", path, "")
		r.AddCookie(cookie)
		if fragment {
			r.Header.Set("HX-Request", "true")
		}
		w := serve(h, r)
		body := html.UnescapeString(w.Body.String())
		if w.Code != 200 || fragment && strings.Contains(body, "<!doctype") {
			t.Fatal("unexpected inspection response", path, w.Code)
		}
		return body
	}
}

func TestAccessRecheckInspectChanges(t *testing.T) {
	source := &recheckConsoleSource{}
	h, m := identityFixtureSource(t, false, observation.DefaultConfig(), source)
	cookie, _ := login(t, h)
	selection := observation.AccessSelection{Generation: m.State().CurrentID, User: "reader", Group: "files", Dataset: "vault/photos"}
	source.mu.Lock()
	source.changed = true
	source.mu.Unlock()
	refreshRecheckFixture(t, m, selection.Generation)
	current := m.State().CurrentID
	for _, fragment := range []bool{false, true} {
		get := recheckGetter(t, h, cookie, fragment)
		body := get(accessRecheckURL(selection))
		if strings.Contains(body, "share-inspect") || strings.Contains(body, "/access-preview?") || strings.Contains(body, "Proposed permissions") {
			t.Fatal("changed selection must be chosen again")
		}
		for _, tc := range []struct{ label, path, filter, want string }{
			{"Look up user", "/users", "reader", "Candidate dedicated groups"},
			{"Look up group", "/groups", "files", "Primary members"},
			{"Search datasets", "/storage/datasets", "vault/photos", `id="row-999"`},
		} {
			q := url.Values{"generation": {current}, "filter": {tc.filter}}
			if tc.path != "/storage/datasets" {
				q.Set("exact", "true")
			}
			target := tc.path + "?" + q.Encode()
			if !strings.Contains(body, `href="`+target+`" hx-get="`+target+`"`) || !strings.Contains(body, ">"+tc.label+"</a>") {
				t.Fatal("missing current observation link", tc.label)
			}
			result := get(target)
			if tc.path == "/storage/datasets" && (!strings.Contains(result, `id="row-998"`) || strings.Contains(result, `id="row-21"`)) {
				t.Fatal("expected only dataset names containing the original name")
			}
			if !strings.Contains(result, tc.want) || strings.Contains(result, "Choose a sharing candidate") || strings.Contains(result, "Proposed permissions") {
				t.Fatal("unexpected current record or automatic selection", tc.label)
			}
		}
	}
	source.mu.Lock()
	defer source.mu.Unlock()
	if source.reads != 2 {
		t.Fatal("inspection initiated collection", source.reads)
	}
}

func TestAccessRecheckQueryAndRecovery(t *testing.T) {
	h, m := identityFixture(t, false)
	cookie, _ := login(t, h)
	q := url.Values{"generation": {m.State().CurrentID}, "user": {"reader"}, "group": {"files"}, "dataset": {"vault/photos"}}
	for _, path := range []string{"/access-recheck", "/api/access-recheck"} {
		for _, missing := range []string{"generation", "user", "group", "dataset"} {
			changed, _ := url.ParseQuery(q.Encode())
			changed.Del(missing)
			r := req("GET", path+"?"+changed.Encode(), "")
			r.AddCookie(cookie)
			if w := serve(h, r); w.Code != 400 {
				t.Fatal("incomplete recheck", path, missing, w.Code)
			}
		}
		for _, extra := range []string{"&user=reader", "&filter=photos", "&limit=1", "&future=yes"} {
			r := req("GET", path+"?"+q.Encode()+extra, "")
			r.AddCookie(cookie)
			if w := serve(h, r); w.Code != 400 {
				t.Fatal("extra recheck field", path, extra, w.Code)
			}
		}
	}
	q.Set("generation", "expired")
	r := req("GET", "/access-recheck?"+q.Encode(), "")
	r.AddCookie(cookie)
	w := serve(h, r)
	if w.Code != 409 || !strings.Contains(w.Body.String(), "Choose from the current Users observation") || strings.Contains(w.Body.String(), "Proposed permissions") {
		t.Fatal("recheck recovery", w.Code)
	}
}

func TestAccessRefreshChangedSelection(t *testing.T) {
	source := &recheckConsoleSource{}
	h, m := identityFixtureSource(t, false, observation.DefaultConfig(), source)
	cookie, csrf := login(t, h)
	id := m.State().CurrentID
	sel := observation.AccessSelection{Generation: id, User: "reader", Group: "files", Dataset: "vault/photos"}
	source.mu.Lock()
	source.changed = true
	source.mu.Unlock()
	refreshRecheckFixture(t, m, id)
	current := m.State().CurrentID
	form := url.Values{"return": {"/access-recheck"}, "generation": {id}, "user": {"reader"}, "group": {"files"}, "dataset": {"vault/photos"}, "csrf": {csrf}}
	r := req("POST", "/refresh", form.Encode())
	r.AddCookie(cookie)
	r.Header.Set("HX-Request", "true")
	w := serve(h, r)
	if w.Code != 200 || w.Header().Get("HX-Retarget") != "#workspace" || w.Header().Get("HX-Replace-Url") != accessRecheckURL(sel) {
		t.Fatal("missing replacement workspace", w.Code, w.Header())
	}
	for _, want := range []string{"Selection changed", "Original identifiers", "999", "Look up user", "Search datasets"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatal("missing changed comparison", want)
		}
	}
	for _, stale := range []string{"Proposed permissions", "share-inspect", `name="return" value="/access-recheck"`, "Collection requested"} {
		if strings.Contains(w.Body.String(), stale) {
			t.Fatal("retained old preview", stale)
		}
	}
	if m.State().Collecting || m.State().CurrentID != current {
		t.Fatal("redundant collection")
	}
}

func TestAccessRefreshSelection(t *testing.T) {
	for _, hx := range []bool{false, true} {
		source := &recheckConsoleSource{}
		h, m := identityFixtureSource(t, false, observation.DefaultConfig(), source)
		cookie, csrf := login(t, h)
		id := m.State().CurrentID
		sel := observation.AccessSelection{Generation: id, User: "reader", Group: "files", Dataset: "vault/photos"}
		r := req("GET", accessPreviewURL(sel), "")
		r.AddCookie(cookie)
		w := serve(h, r)
		for _, field := range []string{`name="return" value="/access-recheck"`, `name="generation" value="` + id + `"`, `name="dataset" value="vault/photos"`, `name="user" value="reader"`, `name="group" value="files"`} {
			if w.Code != 200 || !strings.Contains(w.Body.String(), field) {
				t.Fatal("missing refresh selection", field, w.Code)
			}
		}
		form := url.Values{"return": {"/access-recheck"}, "generation": {id}, "user": {"reader"}, "group": {"files"}, "dataset": {"vault/photos"}, "csrf": {csrf}}
		post := func(current string) {
			r = req("POST", "/refresh", form.Encode())
			r.AddCookie(cookie)
			if hx {
				r.Header.Set("HX-Request", "true")
			}
			w = serve(h, r)
			want := accessRecheckURL(sel)
			if hx && current != "" {
				if w.Code != 200 || w.Header().Get("HX-Retarget") != "#workspace" || w.Header().Get("HX-Replace-Url") != want || !strings.Contains(w.Body.String(), "Selection unchanged") || !strings.Contains(w.Body.String(), `name="generation" value="`+current+`"`) {
					t.Fatal("missing available comparison", w.Code, w.Header())
				}
			} else if hx {
				if w.Header().Get("HX-Replace-Url") != "" || w.Header().Get("HX-Retarget") != "" || !strings.Contains(w.Body.String(), `id="refresh-status"`) {
					t.Fatal("successful refresh must only update status")
				}
				if w.Code != 200 || !strings.Contains(w.Body.String(), `href="`+html.EscapeString(want)+`"`) || !strings.Contains(w.Body.String(), "Recheck selection") || strings.Contains(w.Body.String(), "Load current observation") {
					t.Fatal("fragment lost selection", w.Code, w.Body.String())
				}
			} else if w.Code != 303 || w.Header().Get("Location") != want {
				t.Fatal("wrong refresh destination", w.Code, w.Header())
			}
		}
		// Hold the source so a repeated submission sees the in-flight collection.
		func() {
			source.mu.Lock()
			defer source.mu.Unlock()
			post("")
			if !m.State().Collecting || hx && !strings.Contains(w.Body.String(), "Collection requested") {
				t.Fatal("missing collection reservation")
			}
			post("")
			if hx && strings.Contains(w.Body.String(), "Collection requested") {
				t.Fatal("duplicate reservation")
			}
		}()
		for deadline := time.Now().Add(time.Second); m.State().CurrentID == id; {
			if time.Now().After(deadline) {
				t.Fatal("collection not published")
			}
			time.Sleep(time.Millisecond)
		}
		current := m.State().CurrentID
		post(current)
		if m.State().Collecting || m.State().CurrentID != current || hx && strings.Contains(w.Body.String(), "Collection requested") {
			t.Fatal("redundant collection")
		}
		r = req("GET", accessRecheckURL(sel), "")
		r.AddCookie(cookie)
		w = serve(h, r)
		if strings.Contains(w.Body.String(), "Original identifiers") || w.Code != 200 || !strings.Contains(w.Body.String(), "Selection unchanged") || !strings.Contains(w.Body.String(), `name="generation" value="`+current+`"`) {
			t.Fatal("did not advance refresh baseline", w.Code)
		}
	}
}

func TestAccessRefreshFallback(t *testing.T) {
	p := &accessPreviewView{Chosen: true, Selection: observation.AccessSelection{Generation: "g", User: "reader", Group: "files", Dataset: "vault/photos"}}
	v := view{Preview: p}
	p.Result.Mount.State = "unavailable"
	if v.RefreshSelection() != nil {
		t.Fatal("missing mount evidence offered comparison")
	}
	p.Result.Mount.State = "mounted"
	p.Selection.Dataset = "vault/" + strings.Repeat("~", 1500)
	if v.RefreshSelection() != nil {
		t.Fatal("oversized encoded selection offered comparison")
	}
}

func TestAccessRefreshRejectsInvalidSelection(t *testing.T) {
	h, m := identityFixture(t, false)
	cookie, csrf := login(t, h)
	id := m.State().CurrentID
	for _, tc := range []struct {
		path, key, value string
		code             int
	}{
		{"/refresh", "return", "//other", 400}, {"/refresh", "group", "archive", 400}, {"/refresh", "dataset", "", 400}, {"/refresh", "generation", "expired", 409}, {"/refresh", "return", "/users", 400}, {"/api/refresh", "return", "/access-recheck", 400}, {"/refresh", "extra", "x", 400}, {"/refresh", "duplicate", "x", 400},
	} {
		form := url.Values{"return": {"/access-recheck"}, "generation": {id}, "user": {"reader"}, "group": {"files"}, "dataset": {"vault/photos"}, "csrf": {csrf}}
		if tc.key == "duplicate" {
			form.Add("dataset", tc.value)
		} else {
			form.Set(tc.key, tc.value)
		}
		r := req("POST", tc.path, form.Encode())
		r.AddCookie(cookie)
		w := serve(h, r)
		if w.Code != tc.code || m.State().Collecting || m.State().CurrentID != id {
			t.Fatal("invalid selection", tc, w.Code)
		}
	}
}

func TestAccessRecheckChangedIDs(t *testing.T) {
	source := &recheckConsoleSource{}
	mounts := []observation.MountRecord{{Type: "zfs", Source: "vault/photos", Path: "/vault/photos"}}
	h, m := identityFixtureCollector(t, observation.DefaultConfig(), source, mounts, func(context.Context) (sharing.LocalDirectory, error) {
		source.mu.Lock()
		defer source.mu.Unlock()
		if source.reads == 1 {
			return sharing.ParseLocalDirectory("reader:*:1001:2001::/:/usr/sbin/nologin\n", "home:*:2001:\nfiles:*:3001:reader\n")
		}
		return sharing.ParseLocalDirectory("reader:*:1002:2002::/:/usr/sbin/nologin\nalpha:*:1001:3001::/:/bin/sh\nbeta:*:1001:3001::/:/bin/sh\n", "home:*:2002:\nfiles:*:3002:reader\nother:*:3001:\n")
	})
	cookie, _ := login(t, h)
	selection := observation.AccessSelection{Generation: m.State().CurrentID, User: "reader", Group: "files", Dataset: "vault/photos"}
	refreshRecheckFixture(t, m, selection.Generation)
	current := m.State().CurrentID
	for _, fragment := range []bool{false, true} {
		get := recheckGetter(t, h, cookie, fragment)
		body := get(accessRecheckURL(selection))
		if strings.Contains(body, "Proposed permissions") || strings.Contains(body, "/access-preview?") {
			t.Fatal("changed IDs retained preview")
		}
		for _, tc := range []struct{ path, id, want string }{
			{"/users", "1001", `id="row-alpha"`}, {"/users", "1002", `id="row-reader"`},
			{"/groups", "2001", "No matches on this page"}, {"/groups", "2002", `id="row-home"`},
			{"/groups", "3001", `id="row-other"`}, {"/groups", "3002", `id="row-files"`},
		} {
			result := get(checkIdentityIDLink(t, body, current, tc.path, tc.id))
			if !strings.Contains(result, tc.want) || strings.Contains(result, `id="detail-title"`) || tc.id == "1001" && !strings.Contains(result, `id="row-beta"`) {
				t.Fatal("unexpected ID results", tc.id)
			}
		}
	}
	source.mu.Lock()
	defer source.mu.Unlock()
	if source.reads != 2 {
		t.Fatal("inspection initiated collection", source.reads)
	}
}

func checkOriginalIdentifiers(t *testing.T, body, gid string) {
	t.Helper()
	_, rest, ok := strings.Cut(body, "<h3>Original identifiers</h3>")
	facts, _, end := strings.Cut(rest, "</dl>")
	if !ok || !end || strings.Contains(facts, "<a ") {
		t.Fatal("missing plain original identifiers")
	}
	for field, id := range map[string]string{"UID": "1001", "Primary GID": "2001", "Dedicated GID": gid, "Dataset GUID": "18446744073709551614", "Pool GUID": "18446744073709551615"} {
		if !strings.Contains(facts, `<dt>`+field+`</dt><dd class="mono">`+id+`</dd>`) {
			t.Errorf("missing original %s %s", field, id)
		}
	}
}

func TestAccessRecheckMissingIdentities(t *testing.T) {
	source := &recheckConsoleSource{}
	mounts := []observation.MountRecord{{Type: "zfs", Source: "vault/photos", Path: "/vault/photos"}}
	h, m := identityFixtureCollector(t, observation.DefaultConfig(), source, mounts, func(context.Context) (sharing.LocalDirectory, error) {
		source.mu.Lock()
		defer source.mu.Unlock()
		if source.reads == 1 {
			return sharing.ParseLocalDirectory("reader:*:1001:2001::/:/usr/sbin/nologin\n", "home:*:2001:\nfiles:*:3001:reader\n")
		}
		return sharing.ParseLocalDirectory("other:*:1001:2001::/:/bin/sh\n", "home:*:2001:\n")
	})
	cookie, _ := login(t, h)
	selection := observation.AccessSelection{Generation: m.State().CurrentID, User: "reader", Group: "files", Dataset: "vault/photos"}
	refreshRecheckFixture(t, m, selection.Generation)
	current := m.State().CurrentID
	path := accessRecheckURL(selection)
	r := req("GET", "/api"+path, "")
	r.AddCookie(cookie)
	w := serve(h, r)
	var result observation.AccessRecheck
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Preview != nil || result.CurrentGeneration != current {
		t.Fatal("invalid missing identity comparison", w.Code)
	}
	for field, before := range map[string]string{"User": "reader", "UID": "1001", "Primary GID": "2001", "Group": "files", "GID": "3001"} {
		if !slices.Contains(result.Changes, observation.AccessChange{Field: field, Before: before, After: "No longer observed"}) {
			t.Errorf("missing previous %s in %v", field, result.Changes)
		}
	}
	for _, fragment := range []bool{false, true} {
		get := recheckGetter(t, h, cookie, fragment)
		body := get(path)
		checkOriginalIdentifiers(t, body, "3001")
		if strings.Count(body, `<td class="mono">No longer observed</td>`) != 5 || strings.Contains(body, "Proposed permissions") || strings.Contains(body, "/access-preview?") {
			t.Fatal("missing bindings must be plain text without a preview")
		}
		for _, tc := range []struct{ path, id, want string }{
			{"/users", "1001", `id="row-other"`},
			{"/groups", "2001", `id="row-home"`},
			{"/groups", "3001", "No matches on this page"},
		} {
			result := get(checkIdentityIDLink(t, body, current, tc.path, tc.id))
			if !strings.Contains(result, tc.want) || strings.Contains(result, `id="detail-title"`) {
				t.Fatal("unexpected former ID lookup", tc.id)
			}
		}
	}
}

func TestAccessRecheckMissingStorage(t *testing.T) {
	const missing = "No longer observed"
	baseline := fixtureSnapshot()
	ds, pool := baseline.Datasets.Data[0], baseline.Pools.Data[0]
	datasetGone := []observation.AccessChange{
		{Field: "Dataset", Before: ds.Name, After: missing},
		{Field: "Dataset GUID", Before: ds.GUID, After: missing},
	}
	poolGone := []observation.AccessChange{
		{Field: "Pool", Before: pool.Name, After: missing},
		{Field: "Pool GUID", Before: pool.GUID, After: missing},
	}
	for _, tc := range []struct {
		name   string
		update func(*inventory.Snapshot)
		want   []observation.AccessChange
	}{
		{"dataset", func(s *inventory.Snapshot) { s.Datasets.Data = nil }, datasetGone},
		{"pool", func(s *inventory.Snapshot) { s.Pools.Data = nil }, poolGone},
		{"both", func(s *inventory.Snapshot) { s.Datasets.Data = nil; s.Pools.Data = nil }, slices.Concat(datasetGone, poolGone)},
		{"replacement pool", func(s *inventory.Snapshot) {
			s.Datasets.Data = nil
			s.Pools.Data[0].GUID = "987"
			s.Pools.Data[0].Health = "DEGRADED"
		}, slices.Concat(datasetGone, []observation.AccessChange{
			{Field: "Pool GUID", Before: pool.GUID, After: "987"},
			{Field: "Pool health", Before: pool.Health, After: "DEGRADED"},
		})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, m := identityFixtureSource(t, false, observation.DefaultConfig(), &recheckConsoleSource{update: tc.update})
			cookie, _ := login(t, h)
			selection := observation.AccessSelection{Generation: m.State().CurrentID, User: "reader", Group: "files", Dataset: ds.Name}
			refreshRecheckFixture(t, m, selection.Generation)
			path := accessRecheckURL(selection)
			r := req("GET", "/api"+path, "")
			r.AddCookie(cookie)
			w := serve(h, r)
			var result observation.AccessRecheck
			if strings.Contains(w.Body.String(), `"Original"`) || w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Preview != nil || result.CurrentGeneration != m.State().CurrentID || !slices.Equal(result.Changes, tc.want) {
				t.Fatal("unexpected storage comparison", w.Code, result.Changes)
			}
			for _, fragment := range []bool{false, true} {
				body := recheckGetter(t, h, cookie, fragment)(path)
				checkOriginalIdentifiers(t, body, "2001")
				for _, change := range tc.want {
					if !strings.Contains(body, `<th scope="row">`+change.Field+`</th>`) || !strings.Contains(body, `<td class="mono">`+change.Before+`</td>`) || !strings.Contains(body, `<td class="mono">`+change.After+`</td>`) {
						t.Fatal("missing comparison", change)
					}
				}
				for _, forbidden := range []string{"Search pools", "share-inspect", "Proposed permissions", "/access-preview?", "Groups with GID", "Users with UID"} {
					if strings.Contains(body, forbidden) {
						t.Fatal("unexpected action", forbidden)
					}
				}
			}
		})
	}
}

func TestAccessRefreshRecovery(t *testing.T) {
	for _, unavailable := range []bool{false, true} {
		source := &recheckConsoleSource{}
		h, m := identityFixtureSource(t, unavailable, observation.DefaultConfig(), source)
		cookie, csrf := login(t, h)
		id := m.State().CurrentID
		generation, status, code := "expired", 409, "generation_expired"
		if unavailable {
			generation, status, code = id, 503, "unavailable"
		}
		form := url.Values{"return": {"/access-recheck"}, "generation": {generation}, "user": {"reader"}, "group": {"files"}, "dataset": {"vault/photos"}, "csrf": {csrf}}
		for _, hx := range []bool{false, true} {
			r := req("POST", "/refresh", form.Encode())
			r.AddCookie(cookie)
			target := ""
			if hx {
				r.Header.Set("HX-Request", "true")
				target = "#workspace"
			}
			w := serve(h, r)
			body := w.Body.String()
			if w.Code != status || w.Header().Get("HX-Retarget") != target || strings.Contains(body, "<!doctype") == hx || !strings.Contains(body, `id="workspace"`) {
				t.Fatalf("refresh recovery %s hx=%t: status %d target %q", code, hx, w.Code, w.Header().Get("HX-Retarget"))
			}
			_, rest, ok := strings.Cut(body, `role="alert">`)
			alert, _, end := strings.Cut(rest, "</section>")
			if !ok || !end || !strings.Contains(alert, code) || !strings.Contains(alert, `href="/users"`) || !strings.Contains(alert, `href="/storage/datasets"`) || !strings.Contains(alert, "Request collection") {
				t.Fatal("missing restart guidance", alert)
			}
			for _, old := range []string{"Proposed permissions", "share-inspect", "vault/photos", `name="generation"`, "/access-recheck"} {
				if strings.Contains(body, old) {
					t.Fatal("retained old selection", old)
				}
			}
		}
		source.mu.Lock()
		reads := source.reads
		source.mu.Unlock()
		if reads != 1 || m.State().Collecting || m.State().CurrentID != id {
			t.Fatal("failed request started collection")
		}
	}
}
