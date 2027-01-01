// SPDX-License-Identifier: BSD-3-Clause
package console

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gonz0w/horvium/internal/observation"
)

// These are observations for an administrator to inspect before commissioning
// file access. A candidate group alone cannot establish sharing readiness.
type identityEligibility struct {
	ID, PrimaryGID    string
	Memberships       []membership
	Candidates        []identityCandidate
	CandidateUser     *identityCandidate
	Blockers, Pending []string
	Stale             bool
	Group             bool
}

type identityCandidate struct{ Name, URL string }

type membership struct {
	Label, Path, Empty string
	Names              []string
}

// Resolve names only in the displayed generation, including non-candidates.
func identityLink(path, generation, name string) identityCandidate {
	return identityCandidate{Name: name, URL: identitySearchURL(path, generation, name, true)}
}

func identitySearchURL(path, generation, filter string, exact bool) string {
	values := url.Values{"generation": {generation}, "filter": {filter}}
	if exact {
		values.Set("exact", "true")
	}
	return path + "?" + values.Encode()
}

// Start at the first page without a selection. A numeric ID may be shared
// by several local records, including records hidden by a candidate filter.
func identityIDLink(path, generation, id string) identityCandidate {
	label := "Users with UID "
	if path == "/groups" {
		label = "Groups with GID "
	}
	values := url.Values{"generation": {generation}, "id": {id}}
	return identityCandidate{Name: label + id, URL: path + "?" + values.Encode()}
}

func (v view) AllMatches() *identityCandidate {
	if v.IdentityID == "" || (v.Filter == "" && !v.CandidatesOnly) || v.Detail != nil || v.CandidatesWithheld {
		return nil
	}
	link := identityIDLink(v.Path, v.Generation, v.IdentityID)
	return &link
}

func (v view) IdentityLinks() []identityCandidate {
	if v.Detail == nil || v.Detail.Eligibility == nil {
		return nil
	}
	e := v.Detail.Eligibility
	links := []identityCandidate{identityIDLink(v.Path, v.Generation, e.ID)}
	if !e.Group {
		links = append(links, identityIDLink("/groups", v.Generation, e.PrimaryGID))
	}
	return links
}

func (p *accessPreviewView) IdentityLinks() []identityCandidate {
	user, group := p.Result.User, p.Result.Group
	generation := p.Result.Generation
	links := []identityCandidate{
		identityIDLink("/users", generation, strconv.FormatUint(uint64(user.UID), 10)),
		identityIDLink("/groups", generation, strconv.FormatUint(uint64(user.PrimaryGID), 10)),
	}
	if group.GID != user.PrimaryGID {
		links = append(links, identityIDLink("/groups", generation, strconv.FormatUint(uint64(group.GID), 10)))
	}
	return links
}

func identityNames(names []string) string {
	if len(names) == 0 {
		return "None observed"
	}
	return strings.Join(names, ", ")
}

func localCheckSummary(blockers, candidates []string, stale bool) string {
	if stale {
		return "Refresh required"
	}
	if len(blockers) > 0 {
		return "Local blockers"
	}
	if len(candidates) > 0 {
		return "Candidate group observed"
	}
	return "Needs a dedicated group"
}

func (a *app) users(r *http.Request, q observation.Query, v *view) (bool, error) {
	p, err := a.manager.Users(r.Context(), q)
	if err != nil {
		return false, err
	}
	v.Generation, v.Total, v.Freshness = p.Generation, p.Total, p.Freshness
	v.Columns = []string{"UID", "Primary group", "Local checks"}
	v.Options = sortOptions("name", "uid")
	v.Options = append(v.Options, option{"candidates", "Candidates first"})
	for _, user := range p.Rows {
		uid, gid := strconv.FormatUint(uint64(user.UID), 10), strconv.FormatUint(uint64(user.PrimaryGID), 10)
		primary := user.PrimaryGroup
		if primary == "" {
			primary = "Unresolved"
		}
		shell := "Interactive or unsupported shell observed"
		if user.NoLogin {
			shell = "No interactive shell observed"
		}
		eligibility := &identityEligibility{ID: uid, PrimaryGID: gid, Blockers: user.Blockers, Pending: user.Pending, Stale: p.Freshness.Stale}
		var primaryNames []string
		if user.PrimaryGroup != "" {
			primaryNames = []string{user.PrimaryGroup}
		}
		eligibility.Memberships = []membership{
			{"Primary group", "/groups", "Unresolved", primaryNames},
			{"Supplementary groups", "/groups", "None observed", user.Supplementary},
		}
		if !p.Freshness.Stale && len(user.Blockers) == 0 {
			for _, name := range user.Candidates {
				selection := observation.AccessSelection{Generation: p.Generation, User: user.Name, Group: name}
				eligibility.Candidates = append(eligibility.Candidates, identityCandidate{Name: name, URL: accessPreviewURL(selection)})
			}
		}
		v.Rows = append(v.Rows, row{
			Key: user.Name, Name: user.Name,
			Cells:       []string{uid, primary + " (" + gid + ")", localCheckSummary(user.Blockers, user.Candidates, p.Freshness.Stale)},
			Facts:       []fact{{"User ID", uid}, {"Primary GID", gid}, {"Login shell", shell}},
			Eligibility: eligibility,
		})
	}
	return p.More, nil
}

func (a *app) groups(r *http.Request, q observation.Query, v *view) (bool, error) {
	p, err := a.manager.Groups(r.Context(), q)
	if err != nil {
		return false, err
	}
	v.Generation, v.Total, v.Freshness = p.Generation, p.Total, p.Freshness
	v.Columns = []string{"GID", "Primary members", "Supplementary members", "Local checks"}
	v.Options = sortOptions("name", "gid")
	v.Options = append(v.Options, option{"candidates", "Candidates first"})
	for _, group := range p.Rows {
		gid := strconv.FormatUint(uint64(group.GID), 10)
		primary, supplementary := identityNames(group.PrimaryMembers), identityNames(group.SupplementaryMembers)
		eligibility := &identityEligibility{ID: gid, Group: true, Blockers: group.Blockers, Stale: p.Freshness.Stale}
		eligibility.Memberships = []membership{
			{"Primary members", "/users", "None observed", group.PrimaryMembers},
			{"Supplementary members", "/users", "None observed", group.SupplementaryMembers},
		}
		summary := "No candidate account"
		if p.Freshness.Stale {
			summary = "Refresh required"
		} else if len(group.Blockers) != 0 {
			summary = "Local blockers"
		} else if group.CandidateUser != "" {
			summary = "Candidate account observed"
			selection := observation.AccessSelection{Generation: p.Generation, User: group.CandidateUser, Group: group.Name}
			eligibility.CandidateUser = &identityCandidate{Name: group.CandidateUser, URL: accessPreviewURL(selection)}
		}
		v.Rows = append(v.Rows, row{
			Key: group.Name, Name: group.Name,
			Cells:       []string{gid, primary, supplementary, summary},
			Facts:       []fact{{"Group ID", gid}},
			Eligibility: eligibility,
		})
	}
	return p.More, nil
}
