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
	observation.AccessDataset
	Membership    string
	Clear         string
	Users, Groups identityCandidate
	First, Last   int
	Rows          []candidateRow
}

func candidateURL(generation, guid string, page observation.CandidateQuery) string {
	q := url.Values{"generation": {generation}, "dataset_guid": {guid}}
	if page.Membership != "" {
		q.Set("membership", page.Membership)
	}
	if page.ExactName {
		q.Set("exact", "true")
	}
	if page.Filter != "" {
		q.Set("filter", page.Filter)
	}
	if page.Offset != 0 {
		q.Set("offset", strconv.Itoa(page.Offset))
	}
	return "/access-preview?" + q.Encode()
}

func (p *accessPreviewView) CandidateURL() string {
	return candidateURL(p.Result.Generation, p.Result.Dataset.GUID, p.CandidatePage)
}

// Candidate return fields describe navigation only. Keep them separate from
// the dataset picker and the selection validated by AccessPreview.
func (a *app) candidateReturn(values url.Values, preview *accessPreviewView) error {
	exact := values.Has("candidate_exact")
	if exact {
		if len(values["candidate_exact"]) != 1 || values.Get("candidate_exact") != "true" {
			return observation.ErrQuery
		}
		values.Del("candidate_exact")
	}
	membership := values.Get("candidate_membership")
	if values.Has("candidate_membership") {
		if len(values["candidate_membership"]) != 1 || membership == "" {
			return observation.ErrQuery
		}
		values.Del("candidate_membership")
	}
	if membership == "" && !exact && !values.Has("candidate_filter") && !values.Has("candidate_offset") {
		return nil
	}
	if len(values) != 6 || values.Get("dataset") == "" || len(values["candidate_filter"]) != 1 || len(values["candidate_offset"]) != 1 {
		return observation.ErrQuery
	}
	page := url.Values{"filter": values["candidate_filter"], "offset": values["candidate_offset"]}
	offset, err := candidateOffset(page)
	if err != nil {
		return err
	}
	filter := page.Get("filter")
	if _, err := a.manager.ValidateDatasetQuery(observation.Query{Filter: filter, Offset: offset}); err != nil {
		return err
	}
	preview.CandidatePage = observation.CandidateQuery{Filter: filter, Offset: offset, ExactName: exact, Membership: membership}
	if !preview.CandidatePage.ValidMembership() {
		return observation.ErrQuery
	}
	values.Del("candidate_filter")
	values.Del("candidate_offset")
	return nil
}

func candidateOffset(q url.Values) (int, error) {
	for name, entries := range q {
		if len(entries) != 1 || len(entries[0]) > 4096 {
			return 0, observation.ErrQuery
		}
		switch name {
		case "generation", "dataset_guid", "filter", "offset", "membership":
		case "exact":
			if entries[0] != "true" {
				return 0, observation.ErrQuery
			}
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
	v.Generation, v.Filter, v.ExactName = q.Get("generation"), q.Get("filter"), q.Has("exact")
	picker.Membership = q.Get("membership")
	query := observation.CandidateQuery{Membership: picker.Membership, Filter: v.Filter, Offset: offset, ExactName: v.ExactName}
	page, err := a.manager.AccessCandidates(r.Context(), v.Generation, q.Get("dataset_guid"), query)
	if err != nil {
		a.fail(w, r, err, false, v)
		return
	}
	picker.AccessDataset = page.Dataset
	picker.Users = identityCandidate{Name: "Search Users", URL: identitySearchURL("/users", v.Generation, v.Filter, v.ExactName)}
	picker.Groups = identityCandidate{Name: "Search Groups", URL: identitySearchURL("/groups", v.Generation, v.Filter, v.ExactName)}
	if len(page.Rows) > 0 {
		picker.First, picker.Last = offset+1, offset+len(page.Rows)
	}
	v.Total = page.Total
	for _, pair := range page.Rows {
		s := observation.AccessSelection{Generation: v.Generation, Dataset: picker.Name, User: pair.User, Group: pair.Group}
		values := previewValues(s)
		if v.Filter != "" || offset != 0 || v.ExactName || picker.Membership != "" {
			if picker.Membership != "" {
				values.Set("candidate_membership", picker.Membership)
			}
			if v.ExactName {
				values.Set("candidate_exact", "true")
			}
			values.Set("candidate_filter", v.Filter)
			values.Set("candidate_offset", strconv.Itoa(offset))
		}
		picker.Rows = append(picker.Rows, candidateRow{pair, "/access-preview?" + values.Encode()})
	}
	if v.Filter != "" || v.ExactName || picker.Membership != "" {
		picker.Clear = candidateURL(v.Generation, picker.GUID, observation.CandidateQuery{})
	}
	if page.More {
		query.Offset = picker.Last
		v.Next = candidateURL(v.Generation, picker.GUID, query)
	}
	if offset > 0 {
		query.Offset = offset - observation.AccessCandidatePageSize
		v.Previous = candidateURL(v.Generation, picker.GUID, query)
	}
	if r.Header.Get("HX-Request") == "true" {
		a.render(w, "workspace", v, http.StatusOK)
	} else {
		a.render(w, "page", v, http.StatusOK)
	}
}
