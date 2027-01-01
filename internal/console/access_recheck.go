// SPDX-License-Identifier: BSD-3-Clause
package console

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/gonz0w/horvium/internal/admin"
	"github.com/gonz0w/horvium/internal/observation"
	"github.com/gonz0w/horvium/internal/sharing"
)

type accessRecheckView struct {
	Result                                 observation.AccessRecheck
	Status                                 string
	Preview                                *accessPreviewView
	UserLookup, GroupLookup, DatasetSearch identityCandidate
}

// IDLookup searches both columns in the compared observation. A previous
// ID may now identify different records or none at all.
func (v *accessRecheckView) IDLookup(field, id string) *identityCandidate {
	var path string
	switch field {
	case "UID":
		path = "/users"
	case "Primary GID", "GID":
		path = "/groups"
	default:
		return nil
	}
	if _, ok := sharing.ParsePublicID(id); !ok {
		return nil
	}
	link := identityIDLink(path, v.Result.CurrentGeneration, id)
	return &link
}

func accessRecheckURL(selection observation.AccessSelection) string {
	values := url.Values{"generation": {selection.Generation}, "user": {selection.User}, "group": {selection.Group}, "dataset": {selection.Dataset}}
	return "/access-recheck?" + values.Encode()
}

func (a *app) accessRecheckAPI(w http.ResponseWriter, r *http.Request) {
	selection, err := parseAccessSelection(r)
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
	selection, err := parseAccessSelection(r)
	if err == nil {
		recheck.Result, err = a.manager.AccessRecheck(r.Context(), selection)
	}
	if err != nil {
		a.fail(w, r, err, false, v)
		return
	}
	a.renderAccessRecheck(w, r, v)
}

func (a *app) renderAccessRecheck(w http.ResponseWriter, r *http.Request, v view) {
	recheck := v.Recheck
	result := recheck.Result
	selection := result.Selection
	v.Generation = result.CurrentGeneration
	switch {
	case len(result.Changes) != 0:
		recheck.Status = "Selection changed"
		// Look up the original names in the compared generation. A name can
		// refer to a replacement, so never carry the old selection forward.
		recheck.UserLookup = identityCandidate{Name: "Look up user", URL: identitySearchURL("/users", v.Generation, selection.User, true)}
		recheck.GroupLookup = identityCandidate{Name: "Look up group", URL: identitySearchURL("/groups", v.Generation, selection.Group, true)}
		search := url.Values{"generation": {v.Generation}, "filter": {selection.Dataset}}
		recheck.DatasetSearch = identityCandidate{Name: "Search datasets", URL: "/storage/datasets?" + search.Encode()}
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

// RefreshSelection carries only a displayed comparison baseline. A changed
// selection must be chosen again. Keep ordinary refresh available otherwise.
func (v view) RefreshSelection() *observation.AccessSelection {
	p := v.Preview
	if v.Recheck != nil {
		p = v.Recheck.Preview
	}
	if v.Error != "" || p == nil || !p.Chosen || p.Result.Mount.State == "unavailable" {
		return nil
	}
	s := p.Selection
	fields := url.Values{"csrf": {v.CSRF}, "return": {"/access-recheck"}, "generation": {s.Generation}, "user": {s.User}, "group": {s.Group}, "dataset": {s.Dataset}}
	// A browser may percent-encode tilde, which url.Values leaves intact.
	encoded := fields.Encode()
	if len(encoded)+2*strings.Count(encoded, "~") > admin.MaxBodyBytes {
		return nil
	}
	return &s
}

func (a *app) refreshAccess(w http.ResponseWriter, r *http.Request) {
	form := r.PostForm
	s := observation.AccessSelection{Generation: form.Get("generation"), User: form.Get("user"), Group: form.Get("group"), Dataset: form.Get("dataset")}
	requested, result, err := a.manager.RefreshAccess(r.Context(), s)
	v := view{Path: "/users", Title: "Recheck selection", Identity: true, CSRF: admin.RequestCSRF(r), State: a.manager.State()}
	fragment := r.Header.Get("HX-Request") == "true"
	if errors.Is(err, observation.ErrExpired) || errors.Is(err, observation.ErrUnavailable) || errors.Is(err, observation.ErrNotRunning) {
		// A status-only update would leave the old permission preview visible.
		v.Recheck = &accessRecheckView{}
		if fragment {
			w.Header().Set("HX-Retarget", "#workspace")
		}
		a.fail(w, r, err, false, v)
		return
	}
	if fragment {
		if err == nil && result.CurrentGeneration != s.Generation {
			w.Header().Set("HX-Retarget", "#workspace")
			w.Header().Set("HX-Replace-Url", accessRecheckURL(s))
			v.Recheck = &accessRecheckView{Result: result}
			a.renderAccessRecheck(w, r, v)
			return
		}
		if err != nil {
			_, v.ErrorCode, v.Error = resultError(err)
		} else {
			v.RefreshLink = accessRecheckURL(s)
			v.CollectionRequested = requested
		}
		a.render(w, "refresh", v, http.StatusOK)
		return
	}
	if err != nil {
		a.fail(w, r, err, false, v)
		return
	}
	http.Redirect(w, r, accessRecheckURL(s), http.StatusSeeOther)
}
