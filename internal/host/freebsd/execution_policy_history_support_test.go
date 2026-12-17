// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/storage"
)

func TestPolicyHistoryFixtureRows(t *testing.T) {
	a, obs, err := policySource(func(string) (storage.Policy, error) { return collectionPolicy(), nil }).Collect(context.Background(), "100")
	if err != nil {
		t.Fatal(err)
	}
	b := storage.Policy{Revision: 1, PoolGUID: "200", PoolName: "second", Scopes: []storage.Scope{{GUID: "201", Name: "second", Properties: []storage.Property{storage.Quota}}}}
	all := []storage.JobState{storage.JobQueued, storage.JobApplying, storage.JobObserving, storage.JobReconcileRequired, storage.JobSucceeded, storage.JobFailed, storage.JobCancelled}
	for _, tc := range []struct {
		name             string
		owners           []storage.Policy
		legacyPool       string
		legacy, property []storage.JobState
	}{
		{"Same", []storage.Policy{a}, "100", all, all},
		{"Other", []storage.Policy{b}, "100", all, all},
		{"Mixed", []storage.Policy{a, b}, "200", all, all},
		{"Completed", []storage.Policy{a}, "", nil, []storage.JobState{storage.JobSucceeded}},
		{"Cancelled", []storage.Policy{b}, "100", []storage.JobState{storage.JobCancelled}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := historyFixtureRow(t, tc.name, a, b, obs)
			if !reflect.DeepEqual(row.policies, tc.owners) || obs.Eligible {
				t.Fatal("changed policy selection or eligibility")
			}
			var legacy, property []storage.JobState
			for _, data := range row.records {
				if j, err := storage.DecodeJobRecord(data); err == nil {
					if j.Intent.PoolGUID != tc.legacyPool {
						t.Fatal("legacy pool")
					}
					legacy = append(legacy, j.History[len(j.History)-1].State)
				} else {
					p, err := storage.DecodePropertyJob(data)
					if err != nil || p.Job().Intent.PoolGUID != "100" {
						t.Fatal("property job", err)
					}
					h := p.Job().History
					property = append(property, h[len(h)-1].State)
				}
			}
			if !reflect.DeepEqual(legacy, tc.legacy) || !reflect.DeepEqual(property, tc.property) {
				t.Fatal("wrong histories", legacy, property)
			}
			reservations, err := storage.BuildJobReservations(row.records)
			if err != nil {
				t.Fatal(err)
			}
			page, err := reservations.RestartPage("", 64)
			if err != nil || len(page) != len(row.records) {
				t.Fatal("missing reservations", err)
			}
		})
	}
}

func TestPolicyHistoryExclusiveDenial(t *testing.T) {
	if !historyDeniedOnly(errors.Join(errors.Join(storage.ErrDenied, nil), nil)) {
		t.Fatal("original denial")
	}
	for _, err := range []error{nil, context.Canceled, errors.Join(storage.ErrDenied, context.DeadlineExceeded), errors.Join(storage.ErrDenied, storage.ErrStateUncertain), errors.Join(storage.ErrDenied, storage.ErrDenied)} {
		if historyDeniedOnly(err) {
			t.Fatal("unrelated or compound failure accepted", err)
		}
	}
}

func historyDeniedOnly(err error) bool {
	for {
		joined, ok := err.(interface{ Unwrap() []error })
		if !ok {
			return err == storage.ErrDenied
		}
		causes := joined.Unwrap()
		if len(causes) != 1 {
			return false
		}
		err = causes[0]
	}
}

type policyHistoryRow struct {
	policies []storage.Policy
	records  [][]byte
	files    map[string][]byte
	relation string
}

func historyFixtureRow(t testing.TB, name string, a, b storage.Policy, obs storage.Observation) policyHistoryRow {
	t.Helper()
	row := policyHistoryRow{files: map[string][]byte{"writer.lock": {}}}
	legacy := a
	switch name {
	case "Same", "Completed":
		row.policies = []storage.Policy{a}
	case "Other", "Cancelled":
		row.policies = []storage.Policy{b}
	case "Mixed":
		row.policies = []storage.Policy{a, b}
		legacy = b
	default:
		t.Fatal("unknown history case")
	}
	letter := func(p storage.Policy) string {
		if p.PoolGUID == a.PoolGUID {
			return "A"
		}
		if p.PoolGUID == b.PoolGUID {
			return "B"
		}
		t.Fatal("unknown data pool")
		return ""
	}
	owners := ""
	for _, p := range row.policies {
		data, err := storage.EncodeOwnershipRecord(p)
		if err != nil {
			t.Fatal(err)
		}
		owners += letter(p)
		row.files["ownership-"+p.PoolGUID+".json"] = data
	}
	states := []storage.JobState{storage.JobQueued, storage.JobApplying, storage.JobObserving, storage.JobReconcileRequired, storage.JobSucceeded, storage.JobFailed, storage.JobCancelled}
	add := func(p storage.Policy, property bool, selected []storage.JobState) string {
		if len(selected) == 0 {
			return "none"
		}
		for _, state := range selected {
			id, data := historyFixtureJob(t, p, obs, property, state, len(row.records)+1)
			row.records = append(row.records, data)
			row.files["job-"+id+".json"] = data
		}
		if len(selected) == 1 {
			return letter(p) + ":" + string(selected[0])
		}
		return letter(p) + ":all"
	}
	old, current := states, states
	if name == "Completed" {
		old, current = nil, []storage.JobState{storage.JobSucceeded}
	}
	if name == "Cancelled" {
		old, current = []storage.JobState{storage.JobCancelled}, nil
	}
	row.relation = "owners=" + owners + " legacy=" + add(legacy, false, old) + " property=" + add(a, true, current)
	return row
}
func historyFixtureJob(t testing.TB, p storage.Policy, obs storage.Observation, property bool, state storage.JobState, n int) (string, []byte) {
	t.Helper()
	at := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	change := storage.Intent{FilesystemGUID: p.Scopes[0].GUID, Property: storage.Quota, Value: "2097152"}
	selection := storage.JobIntent{PlanID: fmt.Sprintf("%064x", 100+n), SubmissionID: fmt.Sprintf("%064x", 200+n), PolicyRevision: p.Revision, PoolGUID: p.PoolGUID, Change: change}
	var intent storage.PropertyIntent
	if property {
		// Only this local copy is eligible for synthetic metadata capture.
		obs.Eligible = true
		plan, err := storage.Build(at, "history-fixture", p, obs, change)
		if err != nil {
			t.Fatal(err)
		}
		intent, err = plan.CapturePropertyIntent(at, "history-fixture", p, obs)
		if err != nil {
			t.Fatal(err)
		}
		selection.PlanID = intent.Review().ID
	}
	j := storage.Job{ID: fmt.Sprintf("%064x", n), Intent: selection, History: []storage.JobTransition{{Revision: 1, At: uint64(at.UnixMilli()), State: storage.JobQueued, Reason: "admitted"}}}
	advance := func(next storage.JobState, reason, digest string) {
		var err error
		j, err = storage.TransitionJob(j, next, j.History[len(j.History)-1].At+1, reason, digest)
		if err != nil {
			t.Fatal(err)
		}
	}
	switch state {
	case storage.JobQueued:
	case storage.JobCancelled:
		advance(state, "operator-cancelled", "")
	case storage.JobReconcileRequired:
		advance(state, "review-expired", "")
	default:
		advance(storage.JobApplying, "launch-intent", "")
		if state != storage.JobApplying {
			digest := fmt.Sprintf("%064x", 300+n)
			advance(storage.JobObserving, "native-observation", digest)
			if state == storage.JobSucceeded {
				advance(state, "verified", digest)
			}
			if state == storage.JobFailed {
				advance(state, "verified-failure", digest)
			}
		}
	}
	if j.History[len(j.History)-1].State != state {
		t.Fatal("wrong final job state")
	}
	var data []byte
	var err error
	if property {
		bound, e := storage.BindPropertyJob(j, intent)
		if e != nil {
			t.Fatal(e)
		}
		data, err = storage.EncodePropertyJob(bound)
	} else {
		data, err = storage.EncodeJobRecord(j)
	}
	if err != nil {
		t.Fatal(err)
	}
	return j.ID, data
}
