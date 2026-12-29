// SPDX-License-Identifier: BSD-3-Clause
package client

import (
	"context"
	"errors"
	"github.com/gonz0w/horvium/internal/observation"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEndpointBoundary(t *testing.T) {
	for _, u := range []string{"https://127.0.0.1:80", "http://localhost:80", "http://192.0.2.1:80", "http://user@127.0.0.1:80", "http://127.0.0.1:80/", "http://127.0.0.1:80?", "http://[::ffff:127.0.0.1]:80", "http://127.0.0.1:0", "http://127.0.0.1:080"} {
		if _, e := New(u); e == nil {
			t.Fatal("unsafe endpoint accepted")
		}
	}
}
func TestNoCredentialRedirectOrRawError(t *testing.T) {
	calls := 0
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; t.Error("redirect followed") }))
	defer target.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, 307) }))
	defer source.Close()
	c, e := New(source.URL)
	if e != nil {
		t.Fatal(e)
	}
	if e = c.Login(context.Background(), strings.Repeat("a", 64)); !errors.Is(e, ErrResponse) {
		t.Fatal("redirect accepted")
	}
	if calls != 0 {
		t.Fatal("credential forwarded")
	}
}
func TestRejectMalformedResponses(t *testing.T) {
	for _, body := range []string{`{"Generation":"a"} {}`, `{"unexpected":"secret"}`, `{"Generation":`} {
		t.Run("bounded failure", func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(body))
			}))
			defer s.Close()
			c, _ := New(s.URL)
			_, e := c.Query(context.Background(), "overview", observation.Query{})
			if !errors.Is(e, ErrResponse) {
				t.Fatal("malformed response accepted")
			}
		})
	}
}

func TestIdentityInventoryQuery(t *testing.T) {
	for _, kind := range []string{"users", "groups"} {
		t.Run(kind, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/api/"+kind || r.URL.Query().Get("generation") != "first" || r.URL.Query().Get("filter") != "local" || r.URL.Query().Get("sort") != "candidates" {
					t.Error("lost inventory selection")
				}
				w.Header().Set("Content-Type", "application/json")
				if kind == "groups" {
					_, _ = w.Write([]byte(`{"Generation":"first","Rows":[{"Name":"local","PrimaryMembers":["lee"],"CandidateUser":"lee"}]}`))
					return
				}
				_, _ = w.Write([]byte(`{"Generation":"first","Rows":[{"Name":"local"}]}`))
			}))
			defer s.Close()
			c, _ := New(s.URL)
			out, err := c.Query(context.Background(), kind, observation.Query{Generation: "first", Filter: "local", Sort: "candidates"})
			if err != nil || out == nil {
				t.Fatal("identity resource unavailable", err)
			}
		})
	}
}

func TestAccessPreview(t *testing.T) {
	sel := observation.AccessSelection{Generation: "first", User: "reader", Group: "files", Dataset: "vault/a+b & c"}
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		q := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/api/access-preview" || len(q) != 4 || q.Get("generation") != sel.Generation || q.Get("user") != sel.User || q.Get("group") != sel.Group || q.Get("dataset") != sel.Dataset {
			t.Error("lost exact selection")
		}
		w.Header().Set("Content-Type", "application/json")
		if calls > 1 {
			_, _ = w.Write([]byte(`{"Generation":"first","User":{"Name":"reader"},"Group":{"Name":"files"},"Dataset":{"name":"vault/a+b & c"},"Allowed":["older preview"]}`))
			return
		}
		_, _ = w.Write([]byte(`{"Mount":{"State":"mounted","Path":"/data","ReadOnly":false,"Nested":0},"Generation":"first","User":{"Name":"reader"},"Group":{"Name":"files"},"Dataset":{"name":"vault/a+b & c"},"Pending":["Verify ACL"]}`))
	}))
	defer server.Close()
	c, _ := New(server.URL)
	p, err := c.AccessPreview(context.Background(), sel)
	if err != nil || len(p.Pending) != 1 {
		t.Fatal("preview unavailable", err)
	}
	if _, e := c.AccessPreview(context.Background(), sel); !errors.Is(e, ErrResponse) {
		t.Fatal("preview missing mount evidence", e)
	}
	sel.Generation = ""
	if _, e := c.AccessPreview(context.Background(), sel); !errors.Is(e, observation.ErrQuery) {
		t.Fatal("missing generation", e)
	}
}

func TestAccessRecheck(t *testing.T) {
	sel := observation.AccessSelection{Generation: "first", User: "reader", Group: "files", Dataset: "vault/a+b"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/api/access-recheck" || len(q) != 4 || q.Get("generation") != "first" || q.Get("user") != "reader" || q.Get("group") != "files" || q.Get("dataset") != "vault/a+b" {
			t.Error("lost recheck selection")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Selection":{"Generation":"first","User":"reader","Group":"files","Dataset":"vault/a+b"},"CurrentGeneration":"second","Changes":[{"Field":"UID","Before":"1001","After":"2001"}]}`))
	}))
	defer server.Close()
	c, _ := New(server.URL)
	out, err := c.AccessRecheck(context.Background(), sel)
	if err != nil || out.CurrentGeneration != "second" || len(out.Changes) != 1 || out.Preview != nil {
		t.Fatal("missing comparison", err)
	}
}
