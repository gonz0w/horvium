// SPDX-License-Identifier: BSD-3-Clause
package console

import (
	"net/http"
	"net/url"

	"github.com/gonz0w/horvium/internal/admin"
	"github.com/gonz0w/horvium/internal/observation"
)

type accessRecheckView struct {
	Result  observation.AccessRecheck
	Status  string
	Preview *accessPreviewView
}

func accessRecheckURL(selection observation.AccessSelection) string {
	values := url.Values{"generation": {selection.Generation}, "user": {selection.User}, "group": {selection.Group}, "dataset": {selection.Dataset}}
	return "/access-recheck?" + values.Encode()
}

func (a *app) accessRecheckAPI(w http.ResponseWriter, r *http.Request) {
	selection, _, err := parseAccessSelection(r, false)
	if err != nil {
		a.fail(w, r, err, true, view{})
		return
	}
	result, err := a.manager.AccessRecheck(r.Context(), selection)
	if err != nil {
		a.fail(w, r, err, true, view{})
		return
	}
	writeJSON(w, result, http.StatusOK)
}

func (a *app) accessRecheck(w http.ResponseWriter, r *http.Request) {
	recheck := &accessRecheckView{}
	v := view{Title: "Recheck selection", Path: "/users", CSRF: admin.RequestCSRF(r), State: a.manager.State(), Identity: true, Recheck: recheck}
	selection, _, err := parseAccessSelection(r, false)
	if err == nil {
		recheck.Result, err = a.manager.AccessRecheck(r.Context(), selection)
	}
	if err != nil {
		a.fail(w, r, err, false, v)
		return
	}
	result := recheck.Result
	v.Generation = result.CurrentGeneration
	switch {
	case len(result.Changes) != 0:
		recheck.Status = "Selection changed"
	case result.CurrentGeneration == result.Selection.Generation:
		recheck.Status = "No newer observation"
	default:
		recheck.Status = "Selection unchanged"
	}
	if len(result.Changes) == 0 && result.Preview != nil {
		current := selection
		current.Generation = result.CurrentGeneration
		picker := current
		picker.Dataset = ""
		recheck.Preview = &accessPreviewView{Selection: current, Result: *result.Preview, Chosen: true, Back: accessPreviewURL(picker), Recheck: accessRecheckURL(current)}
	}
	if r.Header.Get("HX-Request") == "true" {
		a.render(w, "workspace", v, http.StatusOK)
	} else {
		a.render(w, "page", v, http.StatusOK)
	}
}
