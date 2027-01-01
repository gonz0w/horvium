// SPDX-License-Identifier: BSD-3-Clause
package console

import (
	"encoding/json"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/inventory"
	"github.com/gonz0w/horvium/internal/observation"
)

func checkPreviewCapacity(t *testing.T, body, used, available, referenced string) {
	t.Helper()
	for _, want := range []string{
		`<dt>Used</dt><dd class="mono">` + used + `</dd>`,
		`<dt>Available</dt><dd class="mono">` + available + `</dd>`,
		`<dt>Referenced</dt><dd class="mono">` + referenced + `</dd>`,
	} {
		if !strings.Contains(body, want) {
			t.Fatal("missing dataset capacity", want)
		}
	}
}

func checkPoolSearch(t *testing.T, h http.Handler, cookie *http.Cookie, fragment bool, body, generation, pool, guid string) string {
	t.Helper()
	target := "/storage/pools?" + url.Values{"generation": {generation}, "filter": {pool}}.Encode()
	body = html.UnescapeString(body)
	if !strings.Contains(body, ">"+pool+"<") || !strings.Contains(body, guid) ||
		!strings.Contains(body, `href="`+target+`" hx-get="`+target+`"`) || !strings.Contains(body, ">Search pools</a>") {
		t.Fatal("missing observed pool or same-generation search", pool, guid)
	}
	r := req("GET", target, "")
	r.AddCookie(cookie)
	if fragment {
		r.Header.Set("HX-Request", "true")
	}
	w := serve(h, r)
	list := w.Body.String()
	if w.Code != 200 || !strings.Contains(list, `id="row-`+guid+`"`) || strings.Contains(list, `id="detail-title"`) || fragment && strings.Contains(list, "<!doctype") {
		t.Fatal("expected matching pool without preselection", pool, w.Code)
	}
	return list
}

func checkFirstUse(t *testing.T, body, dataset, mount, group, membership string) {
	t.Helper()
	_, rest, ok := strings.Cut(body, `<h2 id="first-use-title">Inspect first use on FreeBSD</h2>`)
	section, _, ended := strings.Cut(rest, "</section>")
	if !ok || !ended {
		t.Fatal("missing first-use comparison")
	}
	for _, want := range []string{
		"<dt>Dataset</dt><dd>" + html.EscapeString(dataset) + "</dd>",
		"<dt>Mount</dt><dd>" + html.EscapeString(mount) + "</dd>",
		"<dt>Selected user</dt><dd>reader (UID 1001)</dd>",
		"<dt>Primary GID</dt><dd>2001</dd>", "Candidate.PrimaryGID",
		"<dt>Dedicated group</dt><dd>" + group + "</dd>",
		`<code>horvium share-inspect -config "$CONFIG" -dataset "$DATASET" -mount "$MOUNT"</code>`,
		"<dt>Candidate membership</dt><dd>" + membership + "</dd>", "Candidate.Membership", "Blockers", "Pending", "Candidate",
	} {
		if !strings.Contains(section, want) {
			t.Fatal("missing first-use detail", want)
		}
	}
	if strings.Count(body, "horvium share-inspect") != 1 || strings.Contains(section, "<form") || strings.Contains(section, "<button") {
		t.Fatal("expected only a static inspection example")
	}
}

func TestAccessPreviewInspectionValues(t *testing.T) {
	const dataset = "vault/photos"
	const mount = "/vault/photos & <family> '$HOME'"
	h, m := identityFixtureMounts(t, false, observation.DefaultConfig(), fixtureSource{}, []observation.MountRecord{{Type: "zfs", Source: dataset, Path: mount}})
	cookie, _ := login(t, h)
	selection := observation.AccessSelection{Generation: m.State().CurrentID, User: "reader", Group: "files", Dataset: dataset}
	for _, fragment := range []bool{false, true} {
		r := req("GET", accessPreviewURL(selection), "")
		r.AddCookie(cookie)
		if fragment {
			r.Header.Set("HX-Request", "true")
		}
		w := serve(h, r)
		if w.Code != 200 || strings.Contains(w.Body.String(), mount) {
			t.Fatal("unsafe or failed inspection preview", w.Code)
		}
		checkFirstUse(t, w.Body.String(), dataset, mount, "files (GID 2001)", "Primary")
		if strings.Contains(w.Body.String(), "Compare groups for this user") {
			t.Fatal("single candidate offered comparison")
		}
	}
}

func TestAccessPreviewInspectionWithheld(t *testing.T) {
	for _, tc := range []struct {
		state   string
		status  int
		records []observation.MountRecord
	}{
		{"unavailable", 200, nil},
		{"missing", 200, []observation.MountRecord{{Type: "zfs", Source: "vault/other", Path: "/vault/other"}}},
		{"stale", 409, []observation.MountRecord{{Type: "zfs", Source: "vault/photos", Path: "/vault/photos"}}},
	} {
		t.Run(tc.state, func(t *testing.T) {
			config := observation.DefaultConfig()
			if tc.state == "stale" {
				config.StaleAfter = time.Nanosecond
			}
			h, m := identityFixtureMounts(t, false, config, fixtureSource{}, tc.records)
			cookie, _ := login(t, h)
			selection := observation.AccessSelection{Generation: m.State().CurrentID, User: "reader", Group: "files", Dataset: "vault/photos"}
			for _, fragment := range []bool{false, true} {
				r := req("GET", accessPreviewURL(selection), "")
				r.AddCookie(cookie)
				if fragment {
					r.Header.Set("HX-Request", "true")
				}
				w := serve(h, r)
				body := w.Body.String()
				if w.Code != tc.status || strings.Contains(body, "first-use-title") || strings.Contains(body, "share-inspect") || tc.status == 200 && !strings.Contains(body, "Unknown ("+tc.state+")") {
					t.Fatal("unexpected first-use guidance or mount state", w.Code)
				}
			}
		})
	}
}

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
	if w.Code != 409 || strings.Contains(w.Body.String(), "share-inspect") || !strings.Contains(w.Body.String(), "Choose from the current Users observation") || !strings.Contains(w.Body.String(), `href="/users"`) || strings.Contains(w.Body.String(), "Proposed permissions") {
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

func TestAccessPreviewDatasetComparison(t *testing.T) {
	for _, health := range []string{"ONLINE", "DEGRADED"} {
		t.Run(health, func(t *testing.T) {
			snapshot := fixtureSnapshot()
			snapshot.Pools.Data[0].Health = health
			snapshot.Pools.Data = append(snapshot.Pools.Data, inventory.Pool{Name: "vault-old", GUID: "777", Health: "ONLINE"})
			snapshot.Datasets.Data = append(snapshot.Datasets.Data,
				inventory.Dataset{Name: "vault", GUID: "22"},
				inventory.Dataset{Name: "absent/photos", GUID: "23"}, inventory.Dataset{Name: "vault-old/photos", GUID: "24"})
			h, m := identityFixtureSource(t, false, observation.DefaultConfig(), capacitySource{snapshot: snapshot})
			cookie, _ := login(t, h)
			selection := observation.AccessSelection{Generation: m.State().CurrentID, User: "reader", Group: "files"}
			for _, fragment := range []bool{false, true} {
				r := req("GET", accessPreviewURL(selection), "")
				r.AddCookie(cookie)
				if fragment {
					r.Header.Set("HX-Request", "true")
				}
				w := serve(h, r)
				body := w.Body.String()
				for _, want := range []string{`<th scope="col">Used</th><th scope="col">Available</th><th scope="col">Referenced</th>`, "Reported pool state", "Mount point", "Observed blockers", "Further checks remain"} {
					if w.Code != 200 || !strings.Contains(body, want) {
						t.Fatal("dataset comparison missing", want, w.Code)
					}
				}
				if fragment && strings.Contains(body, "<!doctype") || strings.Contains(body, "Ready to share") {
					t.Fatal("comparison context changed")
				}
				rows := regexp.MustCompile(`(?s)<tbody>(.*?)</tbody>`).FindStringSubmatch(body)
				if len(rows) != 2 {
					t.Fatal("missing comparison rows")
				}
				entries := regexp.MustCompile(`(?s)<tr>.*?</tr>`).FindAllString(rows[1], -1)
				if len(entries) != 5 {
					t.Fatal("expected all five dataset rows", len(entries))
				}
				for _, row := range entries {
					if !strings.Contains(row, ">vault/photos</a>") && (strings.Contains(row, "Read-only mount") || strings.Contains(row, "Nested mounts")) {
						t.Fatal("invented mount facts", row)
					}
					switch {
					case strings.Contains(row, ">vault-old/photos</a>"):
						checkPoolSearch(t, h, cookie, fragment, row, selection.Generation, "vault-old", "777")
					case strings.Contains(row, ">vault/photos</a>"):
						list := checkPoolSearch(t, h, cookie, fragment, row, selection.Generation, "vault", "18446744073709551615")
						if !strings.Contains(list, `id="row-777"`) {
							t.Fatal("expected both pools matching the substring")
						}
						if !strings.Contains(row, `<td class="mono">123 B</td><td class="mono">456 B</td><td class="mono">789 B</td>`) {
							t.Fatal("wrong dataset capacity", row)
						}
						if !strings.Contains(row, "/vault/photos") || !strings.Contains(row, health) || !strings.Contains(row, "Read-only mount: No") || !strings.Contains(row, "Nested mounts: 0") {
							t.Fatal("mounted dataset facts missing", row)
						}
						if strings.Contains(row, "The pool is not online and healthy.") != (health != "ONLINE") {
							t.Fatal("pool blockers differ from preview", row)
						}
					case strings.Contains(row, "vault/&lt;img"):
						if !strings.Contains(row, "Unknown (missing)") || !strings.Contains(row, "No ZFS mount was observed for this dataset.") || !strings.Contains(row, `href="/access-preview?`) {
							t.Fatal("blocked dataset cannot be inspected", row)
						}
					case strings.Contains(row, ">vault</a>"):
						if !strings.Contains(row, "A pool root cannot be shared.") {
							t.Fatal("pool root blocker missing", row)
						}
					case strings.Contains(row, "absent/photos"):
						if !strings.Contains(row, "Pool unavailable") || strings.Contains(row, "href=") || strings.Contains(row, "/vault/photos") {
							t.Fatal("unavailable pool offered a selection or mount facts", row)
						}
					default:
						t.Fatal("unexpected comparison row", row)
					}
				}
			}
		})
	}
}

func TestAccessPreviewBlockedMountDetails(t *testing.T) {
	h, m := identityFixtureMounts(t, false, observation.DefaultConfig(), fixtureSource{}, []observation.MountRecord{
		{Type: "zfs", Source: "vault/photos", Path: "/vault/photos", ReadOnly: true},
		{Type: "tmpfs", Path: "/vault/photos/a"},
		{Type: "tmpfs", Path: "/vault/photos/b"},
		{Type: "autofs", Path: "/vault"},
	})
	cookie, _ := login(t, h)
	id := m.State().CurrentID
	account := "/access-preview?generation=" + id + "&user=reader&group=files"
	for _, tc := range []struct{ path, mode, nested string }{
		{account + "&filter=photos", "Read-only mount: Yes", "Nested mounts: 2"},
		{"/access-preview?generation=" + id + "&dataset_guid=18446744073709551614&filter=reader", "<dt>Read-only mount</dt><dd>Yes</dd>", "<dt>Nested mounts</dt><dd>2</dd>"},
		{account + "&dataset=vault/photos", "<dt>Read-only mount</dt><dd>Yes</dd>", "<dt>Nested mounts</dt><dd>2</dd>"},
	} {
		for _, fragment := range []bool{false, true} {
			r := req("GET", tc.path, "")
			r.AddCookie(cookie)
			if fragment {
				r.Header.Set("HX-Request", "true")
			}
			w := serve(h, r)
			if strings.Contains(w.Body.String(), "share-inspect") || strings.Contains(w.Body.String(), "first-use-title") {
				t.Fatal("blocked mount offered inspection")
			}
			for _, want := range []string{tc.mode, tc.nested, "An ancestor mount is neither ZFS nor UFS.", "The filesystem is mounted read-only.", "Other filesystems are mounted inside this tree."} {
				if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
					t.Fatalf("%s fragment %t status %d missing %q", tc.path, fragment, w.Code, want)
				}
			}
		}
	}
}

func TestAccessPreviewReturnToResults(t *testing.T) {
	snapshot := fixtureSnapshot()
	snapshot.Datasets.Data = append(snapshot.Datasets.Data, inventory.Dataset{Name: "vault/photos-old", GUID: "22", Used: 456, Available: 100, Referenced: 999})
	h, m := identityFixtureSource(t, false, observation.DefaultConfig(), capacitySource{snapshot: snapshot})
	cookie, _ := login(t, h)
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
				t.Fatalf("GET %s: got %d, want %d", path, w.Code, status)
			}
			return w.Body.String()
		}
		follow := func(body, label string) string {
			t.Helper()
			match := regexp.MustCompile(`<a href="([^"]+)" hx-get="([^"]+)"[^>]*>` + regexp.QuoteMeta(label) + `</a>`).FindStringSubmatch(body)
			if len(match) != 3 || match[1] != match[2] {
				t.Fatal("missing or mismatched navigation", label)
			}
			return html.UnescapeString(match[1])
		}
		q := url.Values{"generation": {m.State().CurrentID}, "user": {"reader"}, "group": {"files"}, "filter": {"photos"}, "sort": {"used"}, "descending": {"true"}, "offset": {"1"}, "limit": {"1"}}
		path := "/access-preview?" + q.Encode()
		row := follow(get(path, 200), "vault/photos")
		chosen := get(row, 200)
		checkPreviewCapacity(t, chosen, "123 B", "456 B", "789 B")
		for key, name := range map[string]string{"available": "vault/photos", "referenced": "vault/photos-old"} {
			first := strings.Replace(strings.Replace(path, "offset=1", "offset=0", 1), "sort=used", "sort="+key, 1)
			selected := follow(get(first, 200), name)
			if follow(get(selected, 200), "Choose another dataset") != first {
				t.Fatal("lost capacity sort", key)
			}
		}
		back := follow(chosen, "Choose another dataset")
		if back != path || follow(get(back, 200), "vault/photos") != row {
			t.Fatal("lost filtered page", back)
		}
		get(strings.Replace(row, "/access-preview?", "/api/access-preview?", 1), 400)
		get(strings.Replace(row, "sort=used", "sort=invalid", 1), 400)
		get(strings.Replace(row, "limit=1", "limit=501", 1), 400)
		get(row+"&offset=1", 400)
		for _, filter := range []string{"photos", "missing & <none>"} {
			q.Set("filter", filter)
			body := get("/access-preview?"+q.Encode(), 200)
			if filter != "photos" && !strings.Contains(body, `colspan="8">No matching datasets`) {
				t.Fatal("empty comparison must span all columns")
			}
			clear := follow(body, "Clear filter")
			q.Set("filter", "")
			q.Set("offset", "0")
			if clear != "/access-preview?"+q.Encode() || !strings.Contains(get(clear, 200), ">vault/photos-old</a>") {
				t.Fatal("clear did not restore the first page", clear)
			}
		}
	}
}
