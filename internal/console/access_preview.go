// SPDX-License-Identifier: BSD-3-Clause
package console

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/gonz0w/horvium/internal/admin"
	"github.com/gonz0w/horvium/internal/inventory"
	"github.com/gonz0w/horvium/internal/observation"
)

// Search within the displayed observation. Substring matches may include
// other pools, so leave the results unselected for GUID comparison.
func poolSearch(generation, name string) identityCandidate {
	values := url.Values{"generation": {generation}, "filter": {name}}
	return identityCandidate{Name: "Search pools", URL: "/storage/pools?" + values.Encode()}
}

type previewDataset struct {
	observation.AccessDataset
	URL string
}

type accessPreviewView struct {
	Selection                   observation.AccessSelection
	Result                      observation.AccessPreview
	Chosen                      bool
	Rows                        []previewDataset
	Next, Previous, Back, Clear string
	Recheck                     string
	Filter, Sort, Desc          string
	Offset, Limit, Total        int
	CandidatePage               observation.CandidateQuery
}

func parseAccessSelection(r *http.Request) (observation.AccessSelection, error) {
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return observation.AccessSelection{}, observation.ErrQuery
	}
	selection, _, err := accessSelectionValues(values, false)
	return selection, err
}

func accessSelectionValues(values url.Values, picker bool) (observation.AccessSelection, observation.Query, error) {
	hasPage := false
	for name, entries := range values {
		allowed := name == "generation" || name == "user" || name == "group" || name == "dataset"
		if picker && !allowed {
			hasPage = true
			allowed = name == "filter" || name == "sort" || name == "descending" || name == "offset" || name == "limit"
		}
		if !allowed || len(entries) != 1 || len(entries[0]) > 4096 {
			return observation.AccessSelection{}, observation.Query{}, observation.ErrQuery
		}
	}
	selection := observation.AccessSelection{Generation: values.Get("generation"), User: values.Get("user"), Group: values.Get("group"), Dataset: values.Get("dataset")}
	if selection.Generation == "" || selection.User == "" || selection.Group == "" || !picker && selection.Dataset == "" {
		return selection, observation.Query{}, observation.ErrQuery
	}
	// Selected Console links carry either the entire return page or none of it.
	if selection.Dataset != "" && hasPage {
		for _, name := range []string{"filter", "sort", "descending", "offset", "limit"} {
			if !values.Has(name) {
				return selection, observation.Query{}, observation.ErrQuery
			}
		}
		if values.Get("sort") == "" {
			return selection, observation.Query{}, observation.ErrQuery
		}
	}
	q := observation.Query{Generation: selection.Generation, Filter: values.Get("filter"), Sort: values.Get("sort")}
	for name, target := range map[string]*int{"offset": &q.Offset, "limit": &q.Limit} {
		if entries, ok := values[name]; ok {
			n, err := strconv.Atoi(entries[0])
			if err != nil || n < 0 || (selection.Dataset != "" && name == "limit" && n == 0) {
				return selection, q, observation.ErrQuery
			}
			*target = n
		}
	}
	if entries, ok := values["descending"]; ok {
		if entries[0] != "true" && entries[0] != "false" {
			return selection, q, observation.ErrQuery
		}
		q.Descending = entries[0] == "true"
	}
	return selection, q, nil
}

func previewValues(s observation.AccessSelection) url.Values {
	values := url.Values{"generation": {s.Generation}, "user": {s.User}, "group": {s.Group}}
	if s.Dataset != "" {
		values.Set("dataset", s.Dataset)
	}
	return values
}

func accessPreviewURL(s observation.AccessSelection) string {
	return "/access-preview?" + previewValues(s).Encode()
}

func previewPickerURL(s observation.AccessSelection, q observation.Query) string {
	values := previewValues(s)
	values.Set("filter", q.Filter)
	values.Set("sort", q.Sort)
	values.Set("descending", strconv.FormatBool(q.Descending))
	values.Set("offset", strconv.Itoa(q.Offset))
	values.Set("limit", strconv.Itoa(q.Limit))
	return "/access-preview?" + values.Encode()
}

func (a *app) accessPreviewAPI(w http.ResponseWriter, r *http.Request) {
	selection, err := parseAccessSelection(r)
	if err != nil {
		a.fail(w, r, err, true, view{})
		return
	}
	result, err := a.manager.AccessPreview(r.Context(), selection)
	if err != nil {
		a.fail(w, r, err, true, view{})
		return
	}
	writeJSON(w, result, http.StatusOK)
}

func (a *app) accessPreview(w http.ResponseWriter, r *http.Request) {
	values, parseErr := url.ParseQuery(r.URL.RawQuery)
	if parseErr == nil && values.Has("dataset_guid") {
		a.accessCandidates(w, r, values)
		return
	}
	preview := &accessPreviewView{}
	v := view{Title: "Permission preview", Path: "/users", CSRF: admin.RequestCSRF(r), State: a.manager.State(), Identity: true, Preview: preview}
	if parseErr != nil || a.candidateReturn(values, preview) != nil {
		a.fail(w, r, observation.ErrQuery, false, v)
		return
	}
	selection, q, err := accessSelectionValues(values, true)
	if err == nil && (selection.Dataset == "" || q.Sort != "") {
		q, err = a.manager.ValidateDatasetQuery(q)
	}
	if err == nil {
		preview.Selection = selection
		preview.Result, err = a.manager.AccessPreview(r.Context(), selection)
	}
	if err != nil {
		a.fail(w, r, err, false, v)
		return
	}
	v.Generation = preview.Result.Generation
	preview.Chosen = selection.Dataset != ""
	if preview.Chosen {
		preview.Recheck = accessRecheckURL(selection)
		back := selection
		back.Dataset = ""
		preview.Back = accessPreviewURL(back)
		if q.Sort != "" {
			preview.Back = previewPickerURL(back, q)
		}
	} else {
		if q.Filter != "" {
			clear := q
			clear.Filter, clear.Offset = "", 0
			preview.Clear = previewPickerURL(selection, clear)
		}
		page, err := a.manager.AccessDatasets(r.Context(), q)
		if err == nil && page.Freshness.Status != inventory.OK {
			err = observation.ErrUnavailable
		}
		if err == nil && page.Freshness.Stale {
			err = observation.ErrExpired
		}
		if err != nil {
			a.fail(w, r, err, false, v)
			return
		}
		preview.Filter, preview.Sort, preview.Desc = q.Filter, q.Sort, strconv.FormatBool(q.Descending)
		preview.Limit, preview.Offset, preview.Total = q.Limit, q.Offset, page.Total
		for _, dataset := range page.Rows {
			row := previewDataset{AccessDataset: dataset}
			if dataset.Pool.Health != "" {
				s := selection
				s.Dataset = dataset.Name
				row.URL = previewPickerURL(s, q)
			}
			preview.Rows = append(preview.Rows, row)
		}
		if page.More {
			next := q
			next.Offset += len(page.Rows)
			preview.Next = previewPickerURL(selection, next)
		}
		if q.Offset > 0 {
			previous := q
			previous.Offset = max(0, q.Offset-q.Limit)
			preview.Previous = previewPickerURL(selection, previous)
		}
	}
	if r.Header.Get("HX-Request") == "true" {
		a.render(w, "workspace", v, http.StatusOK)
	} else {
		a.render(w, "page", v, http.StatusOK)
	}
}
