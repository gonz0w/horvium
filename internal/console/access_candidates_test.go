// SPDX-License-Identifier: BSD-3-Clause
package console

import (
	"context"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/inventory"
	"github.com/gonz0w/horvium/internal/observation"
	"github.com/gonz0w/horvium/internal/sharing"
)

func TestDatasetFirstPermissions(t *testing.T) {
	var groups []string
	for i := 0; i < 52; i++ {
		groups = append(groups, fmt.Sprintf("team-%02d", i))
	}
	h, m := identityFixtureSource(t, false, observation.DefaultConfig(), fixtureSource{}, groups...)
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
		checkPreviewCapacity(t, body, "123 B", "456 B", "789 B")
		for _, want := range []string{"vault/photos", guid, "Reported pool state", "ONLINE", "Mount point", "/vault/photos", "Observed blockers", "No blocker observed", "Further checks remain", "reader", "files", "1001", "2001", "1–50 of 53", ">files</a><br>Primary GID: 2001", "Filter by user or candidate group", "No access granted"} {
			if !strings.Contains(body, want) {
				t.Fatal("missing picker detail", want)
			}
		}
		if strings.Contains(body, "archive") || strings.Contains(body, ">operator<") {
			t.Fatal("noncandidate shown")
		}
		for _, tc := range []struct {
			search, label, path, filter, want string
			exact                             bool
		}{
			{"&filter=team&offset=50", "team-51", "/groups", "team-51", "Supplementary members", true},
			{"&filter=team&offset=50", "reader", "/users", "reader", "Candidate dedicated groups", true},
			{"&filter=team&offset=50", "Search Groups", "/groups", "team", "row-team-00", false},
			{"&filter=oper", "Search Users", "/users", "oper", "row-operator", false},
			{"&filter=operator&exact=true", "Search Users", "/users", "operator", "The account permits an interactive login", true},
			{"&filter=archive&exact=true", "Search Groups", "/groups", "archive", "Supplementary members", true},
			{"&filter=Reader&exact=true", "Search Users", "/users", "Reader", "No exact match", true},
			{"&filter=absent%26%3C&exact=true", "Search Groups", "/groups", "absent&<", "No exact match", true},
			{"", "Search Users", "/users", "", "row-operator", false},
		} {
			target := link(get(picker+tc.search, 200), tc.label)
			u, err := url.Parse(target)
			if err != nil {
				t.Fatal(err)
			}
			q := u.Query()
			if u.Path != tc.path || q.Get("generation") != id || q.Get("filter") != tc.filter || q.Has("exact") != tc.exact ||
				q.Has("candidates") || q.Has("offset") || q.Has("dataset_guid") || !strings.Contains(get(target, 200), tc.want) {
				t.Fatal("candidate identity inspection", tc.label, target)
			}
		}
		for group, membership := range map[string]string{"files": "Primary", "team-51": "Supplementary"} {
			results := get(picker+"&exact=true&filter="+group, 200)
			if !strings.Contains(results, ">Membership</th>") || !strings.Contains(results, "<td>"+membership+"</td>") {
				t.Fatal("missing candidate membership", group)
			}
			if !strings.Contains(results, ">Candidate group</th>") || !strings.Contains(results, ">Primary group</th>") ||
				!strings.Contains(results, ">files</a><br>Primary GID: 2001") || link(results, "files") != "/groups?exact=true&filter=files&generation="+id {
				t.Fatal("missing primary group on candidate row", group)
			}
			if group == "team-51" && !strings.Contains(results, ">team-51</a></th><td>3051</td>") {
				t.Fatal("supplementary candidate lost its GID")
			}
			chosen := get(link(results, "Preview permissions"), 200)
			checkPoolSearch(t, h, cookie, fragment, chosen, id, "vault", "18446744073709551615")
			datasets := get(link(chosen, "Choose another dataset"), 200)
			if group == "team-51" {
				checkFirstUse(t, chosen, "vault/photos", "/vault/photos", "team-51 (GID 3051)", "Supplementary")
			}
			if strings.Contains(results, "share-inspect") || strings.Contains(datasets, "share-inspect") {
				t.Fatal("picker offered inspection before selection")
			}
			for _, view := range []string{chosen, datasets} {
				checkIdentityIDLink(t, view, id, "/users", "1001")
				checkIdentityIDLink(t, view, id, "/groups", "2001")
				if group == "team-51" {
					checkIdentityIDLink(t, view, id, "/groups", "3051")
				}
				if !strings.Contains(view, "<dt>Candidate membership</dt><dd>"+membership+"</dd>") ||
					!strings.Contains(view, `<dt>Primary GID</dt><dd class="mono">2001</dd>`) ||
					link(view, "files") != "/groups?exact=true&filter=files&generation="+id {
					t.Fatal("missing primary group or candidate relationship", group)
				}
				if group == "team-51" && !strings.Contains(view, `<dt>GID</dt><dd class="mono">3051</dd>`) {
					t.Fatal("candidate GID replaced by primary GID")
				}
			}
		}
		direct := accessPreviewURL(observation.AccessSelection{Generation: id, User: "reader", Group: "files", Dataset: "vault/photos"})
		if link(body, "Preview permissions") != direct || link(get(direct, 200), "Choose another account") != picker {
			t.Fatal("direct preview must return to first page")
		}
		numeric := get(picker+"&uid=1001&gid=3051&primary_gid=2001&membership=supplementary&filter=reader&exact=true", 200)
		for _, want := range []string{`name="uid" value="1001"`, `name="gid" value="3051"`, `name="primary_gid" value="2001"`, "1–1 of 1", "team-51"} {
			if !strings.Contains(numeric, want) {
				t.Fatal("missing numeric candidate filter", want)
			}
		}
		checkIdentityIDLink(t, numeric, id, "/users", "1001")
		checkIdentityIDLink(t, numeric, id, "/groups", "3051")
		checkIdentityIDLink(t, numeric, id, "/groups", "2001")
		sameGroup := get(picker+"&gid=2001&primary_gid=2001", 200)
		if strings.Count(sameGroup, "Groups with GID 2001") != 1 {
			t.Fatal("duplicate or missing group lookup")
		}
		chosenByID := link(numeric, "Preview permissions")
		selectedByID := get(chosenByID, 200)
		compare := link(selectedByID, "Compare groups for this user")
		if compare != picker+"&uid=1001" {
			t.Fatal("comparison retained unrelated filters", compare)
		}
		allGroups := get(compare, 200)
		if !strings.Contains(allGroups, "1–50 of 53") || strings.Contains(allGroups, "Proposed permissions") || !strings.Contains(allGroups, "<td>Primary</td>") || !strings.Contains(allGroups, "<td>Supplementary</td>") {
			t.Fatal("comparison lost groups or selected one")
		}
		if link(get(link(allGroups, "Preview permissions"), 200), "Choose another account") != compare {
			t.Fatal("lost comparison after choosing a group")
		}
		backByID := link(selectedByID, "Choose another account")
		if link(get(backByID, 200), "Preview permissions") != chosenByID || !strings.Contains(backByID, "uid=1001") || !strings.Contains(backByID, "primary_gid=2001") || !strings.Contains(backByID, "gid=3051") || link(numeric, "Clear filter") != picker {
			t.Fatal("numeric return", backByID)
		}
		get("/api"+chosenByID, 400)
		byPrimary := picker + "&primary_gid=2001"
		firstByPrimary := get(byPrimary, 200)
		nextByPrimary := link(firstByPrimary, "Next page")
		lastByPrimary := get(nextByPrimary, 200)
		if !strings.Contains(nextByPrimary, "primary_gid=2001") || link(lastByPrimary, "Previous page") != byPrimary || link(get(link(lastByPrimary, "Preview permissions"), 200), "Choose another account") != nextByPrimary || link(firstByPrimary, "Clear filter") != picker {
			t.Fatal("primary GID paging and return")
		}
		mismatch := get(picker+"&gid=3051&primary_gid=3051", 200)
		checkIdentityIDLink(t, mismatch, id, "/groups", "3051")
		if !strings.Contains(mismatch, "No matching candidates") || strings.Contains(mismatch, "Preview permissions") {
			t.Fatal("matched dedicated GID as primary")
		}
		byUID := get(picker+"&uid=1001&gid=&primary_gid=", 200)
		nextByUID := link(byUID, "Next page")
		later := get(nextByUID, 200)
		if !strings.Contains(nextByUID, "uid=1001") || link(later, "Previous page") != picker+"&uid=1001" || link(get(link(later, "Preview permissions"), 200), "Choose another account") != nextByUID {
			t.Fatal("UID paging")
		}
		for _, suffix := range []string{"&uid=0", "&gid=4294967294", "&gid=2001&membership=supplementary", "&uid=1002&gid=3051"} {
			empty := get(picker+suffix, 200)
			if !strings.Contains(empty, "No matching candidates") || strings.Contains(empty, "Preview permissions") || link(empty, "Clear filter") != picker {
				t.Fatal("empty ID filter", suffix)
			}
		}
		blocked := get(picker+"&uid=1002", 200)
		if result := get(checkIdentityIDLink(t, blocked, id, "/users", "1002"), 200); !strings.Contains(result, `id="row-operator"`) || strings.Contains(result, `id="detail-title"`) {
			t.Fatal("blocked ID lookup")
		}
		for _, suffix := range []string{"&primary_gid=01", "&primary_gid=4294967295", "&primary_gid=1&primary_gid=2", "&uid=01", "&gid=4294967295", "&uid=-1", "&gid=1&gid=1", "&uid=1&uid=", "&gid=+1"} {
			get(picker+suffix, 400)
		}
		for _, suffix := range []string{"&candidate_primary_gid=2001", "&candidate_filter=&candidate_offset=0&candidate_primary_gid=", "&candidate_filter=&candidate_offset=0&candidate_primary_gid=01", "&candidate_uid=1", "&candidate_gid=", "&candidate_filter=&candidate_offset=0&candidate_gid=01", "&candidate_filter=&candidate_offset=0&candidate_uid=2&candidate_uid=2", "&uid=1001"} {
			get(direct+suffix, 400)
		}
		primary := get(picker+"&membership=primary", 200)
		if !strings.Contains(primary, `value="primary" selected`) || !strings.Contains(primary, "1–1 of 1") || strings.Contains(primary, "team-") ||
			link(get(link(primary, "Preview permissions"), 200), "Choose another account") != picker+"&membership=primary" {
			t.Fatal("primary membership selection")
		}
		if !strings.Contains(get(picker+"&membership=", 200), "1–50 of 53") {
			t.Fatal("empty membership must include both types")
		}
		miss := get(picker+"&filter=team&membership=primary", 200)
		checkPreviewCapacity(t, miss, "123 B", "456 B", "789 B")
		if !strings.Contains(miss, "No matching candidates") || link(miss, "Clear filter") != picker {
			t.Fatal("combined filter recovery")
		}
		firstPage := get(picker+"&membership=supplementary&filter=reader&exact=true", 200)
		nextPage := link(firstPage, "Next page")
		lastPage := get(nextPage, 200)
		if !strings.Contains(lastPage, ">files</a><br>Primary GID: 2001") || strings.Contains(miss, "Primary GID:") {
			t.Fatal("primary group context did not follow candidate results")
		}
		for _, page := range []string{body, miss, lastPage} {
			checkPoolSearch(t, h, cookie, fragment, page, id, "vault", "18446744073709551615")
			if !strings.Contains(page, "<dt>Read-only mount</dt><dd>No</dd>") || !strings.Contains(page, "<dt>Nested mounts</dt><dd>0</dd>") {
				t.Fatal("missing mount details while browsing candidates")
			}
		}
		if !strings.Contains(firstPage, "1–50 of 52") || !strings.Contains(lastPage, "51–52 of 52") ||
			!strings.Contains(lastPage, `value="supplementary" selected`) || strings.Contains(lastPage, `name="offset"`) ||
			link(lastPage, "Clear filter") != picker || link(get(link(lastPage, "Previous page"), 200), "Next page") != nextPage {
			t.Fatal("membership paging")
		}
		for label, path := range map[string]string{"Search Users": "/users", "Search Groups": "/groups"} {
			if link(lastPage, label) != path+"?exact=true&filter=reader&generation="+id {
				t.Fatal("identity search scope", label)
			}
		}
		selection := link(lastPage, "Preview permissions")
		if link(get(selection, 200), "Choose another account") != nextPage {
			t.Fatal("lost membership on return")
		}
		get("/api"+selection, 400)
		for _, bad := range []string{picker + "&membership=other", picker + "&membership=&membership=primary", direct + "&candidate_membership=primary", selection + "&candidate_membership=primary", direct + "&candidate_offset=0&candidate_filter=&candidate_membership=", direct + "&candidate_offset=0&candidate_filter=&candidate_membership=other", direct + "&membership=primary"} {
			get(bad, 400)
		}
		exact := picker + "&exact=true"
		for _, term := range []string{"read", "Reader", "team"} {
			miss := get(exact+"&filter="+term, 200)
			if !strings.Contains(miss, "No exact match") || strings.Contains(miss, "Preview permissions") || link(miss, "Clear filter") != picker {
				t.Fatal("exact search recovery", term)
			}
		}
		if results := get(exact+"&filter=files&membership=supplementary", 200); !strings.Contains(results, "No exact match") {
			t.Fatal("primary name matched unrelated supplementary candidates")
		}
		group := get(exact+"&filter=team-51", 200)
		if !strings.Contains(group, "1–1 of 1") || !strings.Contains(group, "team-51") {
			t.Fatal("exact group search must precede paging")
		}
		for _, term := range []string{"", "reader"} {
			first := get(exact+"&filter="+term, 200)
			next := link(first, "Next page")
			last := get(next, 200)
			if !strings.Contains(last, "/vault/photos") || !strings.Contains(last, "51–53 of 53") || !strings.Contains(last, `name="exact" value="true" checked`) ||
				!strings.Contains(link(last, "Previous page"), "exact=true") || link(last, "Clear filter") != picker {
				t.Fatal("exact mode lost on page change", term)
			}
			selected := link(last, "Preview permissions")
			if link(get(selected, 200), "Choose another account") != next {
				t.Fatal("exact mode lost on return", term)
			}
			get("/api"+selected, 400)
		}
		for _, bad := range []string{picker + "&exact=false", exact + "&exact=true", direct + "&candidate_exact=true",
			direct + "&candidate_filter=reader&candidate_offset=0&candidate_exact=false",
			direct + "&candidate_filter=reader&candidate_offset=0&candidate_exact=true&candidate_exact=true"} {
			get(bad, 400)
		}
		for _, page := range []string{
			"/access-preview?dataset_guid=" + guid + "&filter=iles&generation=" + id,
			"/access-preview?dataset_guid=" + guid + "&filter=read&generation=" + id,
			link(get(picker+"&filter=team", 200), "Next page"),
			link(body, "Next page"),
		} {
			results := get(page, 200)
			preview := link(results, "Preview permissions")
			chosen := get(preview, 200)
			back := link(chosen, "Choose another account")
			if !strings.Contains(chosen, "/vault/photos") || back != page || link(get(back, 200), "Preview permissions") != preview {
				t.Fatal("lost candidate page", page, back)
			}
			if strings.Contains(page, "filter=team") {
				returned := get(back, 200)
				if !strings.Contains(returned, "51–52 of 52") || link(returned, "Clear filter") != picker {
					t.Fatal("incorrect filtered page or clear link")
				}
				second := link(returned[strings.Index(returned, "team-51"):], "Preview permissions")
				if second == preview || link(get(second, 200), "Choose another account") != page {
					t.Fatal("second comparison lost candidate page")
				}
			}
			get("/api"+preview, 400)
		}
		for _, suffix := range []string{"&candidate_filter=x", "&candidate_offset=50", "&candidate_filter=x&candidate_offset=1", "&candidate_filter=x&candidate_offset=0&candidate_offset=50", "&candidate_filter=%00&candidate_offset=0", "&candidate_filter=x&candidate_offset=0&sort=name&limit=50&offset=0&descending=false&filter="} {
			get(direct+suffix, 400)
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

func TestDatasetFirstBlockedChecks(t *testing.T) {
	snapshot := fixtureSnapshot()
	snapshot.Pools.Data[0].Health = "DEGRADED"
	snapshot.Datasets.Data = append(snapshot.Datasets.Data, inventory.Dataset{Name: "vault", GUID: "22"})
	h, m := identityFixtureSource(t, false, observation.DefaultConfig(), capacitySource{snapshot: snapshot})
	cookie, _ := login(t, h)
	path := "/access-preview?dataset_guid=22&generation=" + m.State().CurrentID
	for _, fragment := range []bool{false, true} {
		for _, suffix := range []string{"", "&filter=absent"} {
			r := req("GET", path+suffix, "")
			r.AddCookie(cookie)
			if fragment {
				r.Header.Set("HX-Request", "true")
			}
			w := serve(h, r)
			body := w.Body.String()
			for _, want := range []string{"DEGRADED", "Unknown (missing)", "<dt>Read-only mount</dt><dd>Unknown</dd>", "<dt>Nested mounts</dt><dd>Unknown</dd>", "A pool root cannot be shared.", "The pool is not online and healthy.", "No ZFS mount was observed for this dataset.", "No access granted"} {
				if w.Code != 200 || !strings.Contains(body, want) {
					t.Fatal("missing dataset finding", want, w.Code)
				}
			}
			if strings.Contains(body, "Preview permissions") != (suffix == "") || strings.Contains(body, "No blocker observed") || strings.Contains(body, "/vault/photos") {
				t.Fatal("blocked selection or mount details changed")
			}
		}
	}
}

func TestDatasetFirstUnresolvedPrimaryGroup(t *testing.T) {
	h, m := identityFixtureCollector(t, observation.DefaultConfig(), fixtureSource{}, nil, func(context.Context) (sharing.LocalDirectory, error) {
		return sharing.LocalDirectory{
			Users:  []sharing.LocalUser{{Name: "reader", UID: 1001, PrimaryGID: 2001, Candidates: []string{"team"}}},
			Groups: []sharing.LocalGroup{{Name: "team", GID: 3001, SupplementaryMembers: []string{"reader"}}},
		}, nil
	})
	cookie, _ := login(t, h)
	for _, fragment := range []bool{false, true} {
		r := req("GET", "/access-preview?dataset_guid=18446744073709551614&generation="+m.State().CurrentID, "")
		r.AddCookie(cookie)
		if fragment {
			r.Header.Set("HX-Request", "true")
		}
		w := serve(h, r)
		if w.Code != 200 || !strings.Contains(w.Body.String(), "<td>Unresolved<br>Primary GID: 2001</td>") {
			t.Fatal("unresolved primary group must retain the observed GID", w.Code)
		}
		for _, path := range []string{"/users?exact=true&filter=reader&generation=", "/access-preview?user=reader&group=team&generation="} {
			r := req("GET", path+m.State().CurrentID, "")
			r.AddCookie(cookie)
			if fragment {
				r.Header.Set("HX-Request", "true")
			}
			body := serve(h, r).Body.String()
			if !strings.Contains(body, "Unresolved") {
				t.Fatal("unresolved primary name replaced")
			}
			target := checkIdentityIDLink(t, body, m.State().CurrentID, "/groups", "2001")
			search := req("GET", target, "")
			search.AddCookie(cookie)
			if fragment {
				search.Header.Set("HX-Request", "true")
			}
			if !strings.Contains(serve(h, search).Body.String(), "No matches on this page") {
				t.Fatal("missing GID substituted a group")
			}
		}
	}
}

func TestAccessRestartFromCurrentObservation(t *testing.T) {
	for _, unavailable := range []bool{false, true} {
		source := &recheckConsoleSource{}
		h, m := identityFixtureSource(t, unavailable, observation.DefaultConfig(), source)
		cookie, _ := login(t, h)
		generation, status := "expired", 409
		if unavailable {
			generation, status = m.State().CurrentID, 503
		}
		selection := observation.AccessSelection{Generation: generation, User: "reader", Group: "files", Dataset: "vault/photos"}
		paths := []string{accessPreviewURL(selection), accessRecheckURL(selection), "/access-preview?dataset_guid=18446744073709551614&filter=reader&primary_gid=2001&generation=" + generation}
		selection.Dataset = ""
		paths = append(paths, accessPreviewURL(selection))
		for _, path := range paths {
			for _, fragment := range []bool{false, true} {
				r := req("GET", path, "")
				r.AddCookie(cookie)
				if fragment {
					r.Header.Set("HX-Request", "true")
				}
				w := serve(h, r)
				body := w.Body.String()
				_, rest, ok := strings.Cut(body, `role="alert">`)
				alert, _, end := strings.Cut(rest, "</section>")
				if w.Code != status || !ok || !end || strings.Contains(body, "<!doctype") == fragment {
					t.Fatalf("unexpected response %s %d fragment %t", path, w.Code, fragment)
				}
				if !strings.Contains(alert, `<a href="/users">Choose from the current Users observation</a>`) || !strings.Contains(alert, `<a href="/storage/datasets">Choose from the current Datasets observation</a>`) || strings.Count(alert, "<a ") != 2 || !strings.Contains(alert, "Request collection") {
					t.Fatal("missing fresh start", alert)
				}
				for _, forbidden := range []string{"Proposed permissions", "share-inspect", `name="generation"`, `name="return" value="/access-recheck"`, "/access-preview?", "/access-recheck?"} {
					if strings.Contains(body, forbidden) {
						t.Fatal("retained stale selection", forbidden)
					}
				}
			}
		}
		if !unavailable {
			for _, path := range []string{"/users", "/storage/datasets"} {
				r := req("GET", path, "")
				r.AddCookie(cookie)
				w := serve(h, r)
				if w.Code != 200 || !strings.Contains(w.Body.String(), m.State().CurrentID) || strings.Contains(w.Body.String(), `id="detail-title"`) {
					t.Fatal("restart did not open current list", path, w.Code)
				}
			}
		}
		source.mu.Lock()
		reads := source.reads
		source.mu.Unlock()
		if reads != 1 {
			t.Fatal("restart triggered collection", reads)
		}
	}
}
