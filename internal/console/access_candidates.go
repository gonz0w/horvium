// SPDX-License-Identifier: BSD-3-Clause
package console

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/gonz0w/horvium/internal/admin"
	"github.com/gonz0w/horvium/internal/observation"
)

type candidateRow struct {
	observation.AccessCandidate
	URL string
}

type candidatePicker struct {
	Dataset, GUID, Clear string
	First, Last          int
	Rows                 []candidateRow
}

func candidateURL(generation, guid, filter string, offset int) string {
	q := url.Values{"generation": {generation}, "dataset_guid": {guid}}
	if filter != "" {
		q.Set("filter", filter)
	}
	if offset != 0 {
		q.Set("offset", strconv.Itoa(offset))
	}
	return "/access-preview?" + q.Encode()
}

func (p *accessPreviewView) CandidateURL() string {
	return candidateURL(p.Result.Generation, p.Result.Dataset.GUID, "", 0)
}

func candidateOffset(q url.Values) (int, error) {
	for name, entries := range q {
		if len(entries) != 1 || len(entries[0]) > 4096 {
			return 0, observation.ErrQuery
		}
		switch name {
		case "generation", "dataset_guid", "filter", "offset":
		default:
			return 0, observation.ErrQuery
		}
	}
	if !q.Has("offset") {
		return 0, nil
	}
	n, err := strconv.Atoi(q.Get("offset"))
	if err != nil || n < 0 || n%observation.AccessCandidatePageSize != 0 {
		return 0, observation.ErrQuery
	}
	return n, nil
}

func (a *app) accessCandidates(w http.ResponseWriter, r *http.Request, q url.Values) {
	picker := &candidatePicker{}
	v := view{Title: "Sharing candidates", Path: "/storage/datasets", CSRF: admin.RequestCSRF(r), State: a.manager.State(), CandidatePicker: picker}
	offset, err := candidateOffset(q)
	if err != nil {
		a.fail(w, r, err, false, v)
		return
	}
	v.Generation, v.Filter = q.Get("generation"), q.Get("filter")
	page, err := a.manager.AccessCandidates(r.Context(), v.Generation, q.Get("dataset_guid"), v.Filter, offset)
	if err != nil {
		a.fail(w, r, err, false, v)
		return
	}
	picker.Dataset, picker.GUID = page.Dataset.Name, page.Dataset.GUID
	if len(page.Rows) > 0 {
		picker.First, picker.Last = offset+1, offset+len(page.Rows)
	}
	v.Total = page.Total
	for _, pair := range page.Rows {
		s := observation.AccessSelection{Generation: v.Generation, Dataset: picker.Dataset, User: pair.User, Group: pair.Group}
		picker.Rows = append(picker.Rows, candidateRow{pair, accessPreviewURL(s)})
	}
	if v.Filter != "" {
		picker.Clear = candidateURL(v.Generation, picker.GUID, "", 0)
	}
	if page.More {
		v.Next = candidateURL(v.Generation, picker.GUID, v.Filter, picker.Last)
	}
	if offset > 0 {
		v.Previous = candidateURL(v.Generation, picker.GUID, v.Filter, offset-observation.AccessCandidatePageSize)
	}
	if r.Header.Get("HX-Request") == "true" {
		a.render(w, "workspace", v, http.StatusOK)
	} else {
		a.render(w, "page", v, http.StatusOK)
	}
}
