// SPDX-License-Identifier: BSD-3-Clause
package console

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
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

func identityFixtureSource(t *testing.T, unavailable bool, config observation.Config, source observation.Source) (http.Handler, *observation.Manager) {
	t.Helper()
	collect := func(context.Context) (sharing.LocalDirectory, error) {
		if unavailable {
			return sharing.LocalDirectory{}, errors.New("fixture identity unavailable")
		}
		return sharing.LocalDirectory{
			Users:  []sharing.LocalUser{{Name: "reader", UID: 1001, PrimaryGID: 2001, PrimaryGroup: "files", Supplementary: []string{"archive"}, Candidates: []string{"files"}, Pending: []string{"Effective NSS lookup remains unverified", "Samba credential remains unverified", "ACL remains unverified"}, NoLogin: true}, {Name: "operator", UID: 1002, PrimaryGID: 2002, PrimaryGroup: "wheel", Blockers: []string{"The account permits an interactive login"}}},
			Groups: []sharing.LocalGroup{{Name: "files", GID: 2001, PrimaryMembers: []string{"reader"}}, {Name: "archive", GID: 2003, SupplementaryMembers: []string{"reader"}}},
		}, nil
	}
	m, err := observation.NewWithSharing(config, source, nil, collect, func(context.Context) (observation.MountTable, error) {
		return observation.MountTable{StateDirectory: "/var/db/horvium", HelperSocket: "/var/run/h.sock", Records: []observation.MountRecord{{Type: "zfs", Source: "vault/photos", Path: "/vault/photos"}}}, nil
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
	var groups observation.Page[sharing.LocalGroup]
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &groups) != nil || groups.Generation != id || len(groups.Rows) != 2 {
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
	for _, path := range []string{"/users", "/groups"} {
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
