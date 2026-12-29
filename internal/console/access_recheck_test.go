// SPDX-License-Identifier: BSD-3-Clause
package console

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/inventory"
	"github.com/gonz0w/horvium/internal/observation"
)

type recheckConsoleSource struct {
	mu      sync.Mutex
	changed bool
	reads   int
}

func (s *recheckConsoleSource) Collect(context.Context, string) (inventory.Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reads++
	result := fixtureSnapshot()
	if s.changed {
		result.Datasets.Data[0].GUID = "999"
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
	h, m := identityFixtureSource(t, false, observation.DefaultConfig(), source)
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
	source.mu.Lock()
	reads := source.reads
	source.mu.Unlock()
	if reads != 1 {
		t.Fatal("recheck initiated collection")
	}
	refreshRecheckFixture(t, m, original)
	current := m.State().CurrentID
	r = req("GET", "/access-recheck?"+q.Encode(), "")
	r.AddCookie(cookie)
	r.Header.Set("HX-Request", "true")
	w = serve(h, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Selection unchanged") || strings.Contains(w.Body.String(), "<!doctype") || !strings.Contains(w.Body.String(), `id="workspace"`) || !strings.Contains(w.Body.String(), "generation="+current) || !strings.Contains(w.Body.String(), "Proposed permissions") {
		t.Fatal("unchanged selection recheck", w.Code)
	}
	r = req("GET", "/api/access-recheck?"+q.Encode(), "")
	r.AddCookie(cookie)
	w = serve(h, r)
	var result observation.AccessRecheck
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Selection.Generation != original || result.CurrentGeneration != current || result.Preview == nil || result.Preview.Generation != current || len(result.Changes) != 0 {
		t.Fatal("recheck JSON parity", w.Code)
	}
}

func TestAccessRecheckChangedSelection(t *testing.T) {
	source := &recheckConsoleSource{}
	h, m := identityFixtureSource(t, false, observation.DefaultConfig(), source)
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
	for _, forbidden := range []string{"Proposed permissions", "Required denials", "Choose another dataset"} {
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
