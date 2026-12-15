// SPDX-License-Identifier: BSD-3-Clause
package storage

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Real dual leases, startup activation, original claim and journal/file syncs.
// Supplied native policy facts remain storage-component fixtures; these tests
// do not assert execution or supervisor completion on behalf of the host owner.
func TestNativeExecutionPropertyRuntimeUFS(t *testing.T) { nativeExecutionPropertyRuntime(t, "ufs") }
func TestNativeExecutionPropertyRuntimeZFS(t *testing.T) { nativeExecutionPropertyRuntime(t, "zfs") }

func nativeExecutionPropertyRuntime(t *testing.T, kind string) {
	restartStorageGuard(t)
	f := newRestoreFixture(t, kind)
	ctx := context.Background()
	for _, cut := range []string{"none", "duplicates", "queued-directory-after-pending", "queued-directory-after-ledger", "queued-pending", "native-pending", "applying-ledger", "outcome-confirmation", "native-clear"} {
		if !t.Run(cut, func(t *testing.T) {
			j, l, _, policy, use := policyStorageSeed(t, f, "runtime-"+cut)
			r, n, err := reviewExecutionStartupPolicy(ctx, j, l, f.read, func(context.Context) (PoolSystemUse, error) { return use, nil }, activationBoot, policy)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			a, err := r.Activate(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			state, err := a.PropertyRuntimeState()
			if err != nil || state != n.pair.native.ledger {
				t.Fatal("original state transfer", err)
			}
			copy := &ExecutionRestartActivation{original: a, runtime: a.runtime}
			if _, err = copy.PropertyRuntimeState(); err == nil {
				t.Fatal("copied activation transferred state")
			}
			var phase string
			hit := false
			var retainedAtDrift [2]executionStartupObjects
			var order []string
			n.runtimeWrap = func(stage string, tx ownershipPublication) ownershipPublication {
				syncDirectory := tx.syncDirectory
				tx.syncDirectory = func() error {
					if e := syncDirectory(); e != nil {
						return e
					}
					order = append(order, phase+"/"+stage)
					if phase == "queued" && cut == "queued-directory-after-"+stage {
						// The real sync/capture already completed. Same inode and
						// same mode still change retained directory ctime.
						retainedAtDrift = n.objects
						hit = true
						return os.Chmod(j, 0700)
					}
					if phase+"-"+stage == cut || stage == cut {
						hit = true
						return ErrUnavailable
					}
					return nil
				}
				return tx
			}
			failed := func(e error) bool {
				if e == nil {
					return false
				}
				if cut == "none" || !hit {
					t.Fatal("unexpected failure before selected cut", e)
				}
				if a.CheckPropertyRuntime(ctx) == nil || a.FinishIdle(ctx) == nil {
					t.Fatal("failed acknowledgement resumed original owner")
				}
				if strings.HasPrefix(cut, "queued-directory-after-") {
					if !errors.Is(e, ErrDrift) || !reflect.DeepEqual(n.objects, retainedAtDrift) || !n.pair.blocked || !n.pair.native.journal.failed || !state.publicationBlocked {
						t.Fatal("full retained directory drift was refreshed or not retired", e)
					}
					if !n.pair.native.journal.ack.Metadata.Pending || n.pair.native.journal.ack.Native.Pending {
						t.Fatal("drift acknowledged confirmation/native authorization")
					}
					for _, step := range order {
						if step == "queued/confirmation" {
							t.Fatal("drift reached another journal write", order)
						}
					}
					if claim, e := state.ClaimPropertyState(nativePropertyJobFixture(t).job.ID); e == nil || claim != nil {
						t.Fatal("drift minted claim authority")
					}
				}
				return true
			}
			job := nativePropertyJobFixture(t)
			phase = "queued"
			ack, duplicate, err := a.PublishRuntimePropertyJob(ctx, nil, job)
			if err != nil && (duplicate || ack.job.ID != "") {
				t.Fatal("failed queued mutation returned acknowledgement")
			}
			if failed(err) {
				return
			}
			if duplicate || !samePropertyRuntimeJob(ack, job) {
				t.Fatal("queued acknowledgement")
			}
			if cut == "duplicates" {
				journalBefore, ledgerBefore := freshNamespaceSnapshot(t, j), freshNamespaceSnapshot(t, l)
				objectsBefore, receiptBefore := n.objects, n.pair.native.journal.ack
				stagesBefore := len(order)
				receipt := state.propertyAdmissions.receipts[job.job.ID]
				newID := strings.Repeat("6", 64)
				for _, id := range []string{job.job.ID, newID} {
					retry := clonePropertyJob(job)
					retry.job.ID = id
					got, duplicate, e := a.PublishRuntimePropertyJob(ctx, nil, retry)
					if e != nil || !duplicate || !samePropertyRuntimeJob(got, job) {
						t.Fatal("strict original duplicate", id, e)
					}
					if a.CheckPropertyRuntime(ctx) != nil {
						t.Fatal("duplicate retired observable original owner")
					}
					if len(order) != stagesBefore || n.pair.native.journal.ack != receiptBefore || n.objects != objectsBefore || !reflect.DeepEqual(freshNamespaceSnapshot(t, j), journalBefore) || !reflect.DeepEqual(freshNamespaceSnapshot(t, l), ledgerBefore) {
						t.Fatal("duplicate wrote journal/census/files")
					}
					if state.propertyAdmissions.active != nil || len(state.propertyAdmissions.receipts) != 1 || state.propertyAdmissions.receipts[job.job.ID] != receipt {
						t.Fatal("duplicate minted claim or admission receipt")
					}
					if _, exists := state.propertyAdmissions.receipts[newID]; exists {
						t.Fatal("changed-ID duplicate minted new authority")
					}
				}
				mismatch := clonePropertyJob(job)
				mismatch.intent.sessionDigest[0] ^= 1
				got, duplicate, e := a.PublishRuntimePropertyJob(ctx, nil, mismatch)
				if e == nil || duplicate || got.job.ID != "" {
					t.Fatal("mismatched retry accepted")
				}
				if len(order) != stagesBefore || n.pair.native.journal.ack != receiptBefore || !reflect.DeepEqual(freshNamespaceSnapshot(t, j), journalBefore) || !reflect.DeepEqual(freshNamespaceSnapshot(t, l), ledgerBefore) || state.propertyAdmissions.active != nil {
					t.Fatal("mismatch wrote retained history or minted authority")
				}
				return
			}
			claim, err := state.ClaimPropertyState(job.job.ID)
			if err != nil {
				t.Fatal(err)
			}
			phase = "native"
			token := strings.Repeat("7", 32)
			if failed(a.BeginRuntimePropertyNative(ctx, job, token)) {
				return
			}
			pending := n.pair.native.journal.ack.Native
			if !pending.Pending || pending.Supervisor != token {
				t.Fatal("original supervisor not durably pending")
			}
			phase = "applying"
			applying, err := TransitionPropertyJob(job, JobApplying, job.job.History[0].At+1, "launch-intent", "")
			if err != nil {
				t.Fatal(err)
			}
			ack, _, err = a.PublishRuntimePropertyJob(ctx, claim, applying)
			if failed(err) {
				return
			}
			if !samePropertyRuntimeJob(ack, applying) || n.pair.native.journal.ack.Native != pending || n.pair.native.journal.ack.Metadata.Pending {
				t.Fatal("metadata confirmation cleared native pending")
			}
			if a.FinishIdle(ctx) == nil {
				t.Fatal("used activation called unused close")
			}
			phase = "observing"
			observing, err := TransitionPropertyJob(applying, JobObserving, applying.job.History[1].At+1, "native-observation", strings.Repeat("d", 64))
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err = a.PublishRuntimePropertyJob(ctx, claim, observing); failed(err) {
				return
			}
			phase = "outcome"
			succeeded, err := TransitionPropertyJob(observing, JobSucceeded, observing.job.History[2].At+1, "verified", strings.Repeat("d", 64))
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err = a.PublishRuntimePropertyJob(ctx, claim, succeeded); failed(err) {
				return
			}
			if n.pair.native.journal.ack.Native != pending {
				t.Fatal("outcome publication cleared native pending")
			}
			phase = "native"
			if failed(a.CompleteRuntimePropertyNative(ctx, succeeded, token)) {
				return
			}
			if cut != "none" {
				t.Fatal("selected cut not reached", cut)
			}
			if n.pair.native.journal.ack.Native.Pending || n.pair.native.journal.ack.Metadata.Pending {
				t.Fatal("exact final acknowledgement")
			}
			stored, err := state.ReadPropertyJob(job.job.ID)
			if err != nil || !samePropertyRuntimeJob(stored, succeeded) {
				t.Fatal("terminal hold history removed", err)
			}
			if len(order) < 5 || order[0] != "queued/pending" || order[1] != "queued/ledger" || order[2] != "queued/confirmation" || order[3] != "native/native-pending" || order[4] != "applying/pending" {
				t.Fatal("journal before ledger and native before applying", order)
			}
			if _, err = os.Stat(filepath.Join(l, "ownership-100.json")); err != nil {
				t.Fatal("policy hold removed", err)
			}
		}) {
			return
		}
	}
}

func samePropertyRuntimeJob(a, b PropertyJob) bool {
	x, e := EncodePropertyJob(a)
	y, f := EncodePropertyJob(b)
	return e == nil && f == nil && string(x) == string(y)
}
