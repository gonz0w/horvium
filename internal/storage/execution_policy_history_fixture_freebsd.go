//go:build freebsd && horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package storage

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

func policyHistoryFixtureGuard(ctx context.Context) error {
	if ctx == nil || os.Getuid() != 0 || os.Geteuid() != 0 {
		return ErrDenied
	}
	for _, name := range []string{"HORVIUM_NATIVE_VM", "HORVIUM_CLOSED_STARTUP_OWNER_VM", "HORVIUM_POLICY_FACTS_VM", "HORVIUM_POLICY_ROOT_HISTORY_VM"} {
		if os.Getenv(name) != "1" {
			return ErrDenied
		}
	}
	return ctx.Err()
}

// Fixture inputs describe controlled metadata. Their states never prove that
// work ran. Keep the expected names and canonical bytes independent of disk.
func policyHistoryFixtureExpected(policies []Policy, records [][]byte) (map[string][]byte, StateCatalog, JobReservations, error) {
	if len(policies) < 1 || len(policies) > 2 || len(records) != 1 && len(records) != 14 {
		return nil, StateCatalog{}, JobReservations{}, ErrLimit
	}
	expected := make(map[string][]byte, len(policies)+len(records))
	add := func(name string, data []byte) error {
		if _, exists := expected[name]; exists {
			return ErrDrift
		}
		expected[name] = bytes.Clone(data)
		return nil
	}
	for _, p := range policies {
		data, e := EncodeOwnershipRecord(p)
		if e != nil {
			return nil, StateCatalog{}, JobReservations{}, e
		}
		if e = add("ownership-"+p.PoolGUID+".json", data); e != nil {
			return nil, StateCatalog{}, JobReservations{}, e
		}
	}
	for _, data := range records {
		if len(data) > maxStateRecordBytes {
			return nil, StateCatalog{}, JobReservations{}, ErrLimit
		}
		job, e := decodeCatalogJob(data)
		if e != nil {
			return nil, StateCatalog{}, JobReservations{}, e
		}
		var canonical []byte
		if p, pe := DecodePropertyJob(data); pe == nil {
			canonical, e = EncodePropertyJob(p)
		} else {
			canonical, e = EncodeJobRecord(job)
		}
		if e != nil || !bytes.Equal(canonical, data) {
			return nil, StateCatalog{}, JobReservations{}, ErrStateRecord
		}
		if e = add("job-"+job.ID+".json", data); e != nil {
			return nil, StateCatalog{}, JobReservations{}, e
		}
	}
	names := make([]string, 0, len(expected)+1)
	names = append(names, stateWriterName)
	for name := range expected {
		names = append(names, name)
	}
	entries, e := stateCatalogNames(names, defaultStateCatalogLimits)
	if e != nil {
		return nil, StateCatalog{}, JobReservations{}, e
	}
	b := newStateCatalogBuilder(defaultStateCatalogLimits)
	for _, entry := range entries {
		if e = b.add(entry, expected[entry.name]); e != nil {
			return nil, StateCatalog{}, JobReservations{}, e
		}
	}
	holds, e := BuildJobReservations(records)
	return expected, b.catalog, holds, e
}

func verifyPolicyHistoryFixtureLedger(ctx context.Context, ledger *StateDirectory, policies []Policy, records [][]byte) error {
	if e := policyHistoryFixtureGuard(ctx); e != nil {
		return e
	}
	expected, want, holds, e := policyHistoryFixtureExpected(policies, records)
	if e != nil {
		return e
	}
	ledger.mu.Lock()
	defer ledger.mu.Unlock()
	seen := 0
	actual, e := ledger.inspectStateRecordsLocked(defaultStateCatalogLimits, nil, "", func(entry stateRecordName, data []byte) error {
		wanted, exists := expected[entry.name]
		if !exists || !bytes.Equal(data, wanted) {
			return ErrDrift
		}
		seen++
		return ctx.Err()
	})
	if e != nil {
		return e
	}
	if seen != len(expected) || !reflect.DeepEqual(actual, want) {
		return ErrDrift
	}
	got, catalog, e := ledger.inspectJobReservationsLocked(defaultStateCatalogLimits, nil, "")
	if e != nil {
		return e
	}
	if !reflect.DeepEqual(catalog, want) || !reflect.DeepEqual(got.Pools(), holds.Pools()) ||
		!reflect.DeepEqual(got.submissions, holds.submissions) || !reflect.DeepEqual(got.plans, holds.plans) {
		return ErrDrift
	}
	before, e := holds.RestartPage("", 64)
	if e != nil {
		return e
	}
	after, e := got.RestartPage("", 64)
	if e != nil {
		return e
	}
	if len(after) != len(records) || !reflect.DeepEqual(before, after) {
		return ErrDrift
	}
	return policyHistoryFixtureGuard(ctx)
}

// VerifyExecutionPolicyHistoryFixture opens independent original leases and
// compares every canonical record, submission, pool hold and restart summary.
// It publishes nothing and cannot return an initialization acknowledgement.
func VerifyExecutionPolicyHistoryFixture(ctx context.Context, journal, ledger string, policies []Policy, records [][]byte) (result error) {
	if e := policyHistoryFixtureGuard(ctx); e != nil {
		return e
	}
	pair, e := OpenExecutionDomainLeases(ctx, journal, ledger)
	if e != nil {
		return e
	}
	defer func() { result = errors.Join(result, pair.Close()) }()
	return verifyPolicyHistoryFixtureLedger(ctx, pair.native.ledger, policies, records)
}

// SeedExecutionPolicyHistoryFixture is a refusal-only seed. Strict legacy and
// property publishers precede journal initialization under both retained leases.
// The resulting closed metadata proves no commissioning or worker shutdown.
func SeedExecutionPolicyHistoryFixture(ctx context.Context, journal, ledger string, read func(context.Context, int) (ExecutionBackingObservation, error), system func(context.Context) (PoolSystemUse, error), boot func(context.Context) ([16]byte, error), policies []Policy, records [][]byte) (result error) {
	if e := policyHistoryFixtureGuard(ctx); e != nil {
		return e
	}
	if read == nil || system == nil || boot == nil {
		return ErrDenied
	}
	if _, _, _, e := policyHistoryFixtureExpected(policies, records); e != nil {
		return e
	}
	if journal == ledger || strings.HasPrefix(journal, ledger+"/") || strings.HasPrefix(ledger, journal+"/") {
		return ErrDenied
	}
	var anchors [2]freshExecutionAnchor
	defer func() {
		for i := len(anchors) - 1; i >= 0; i-- {
			if anchors[i].parent != nil {
				result = errors.Join(result, anchors[i].parent.Close())
			}
		}
	}()
	// Validate both absent names before creating either. Retain the protected
	// parent descriptors through final publication and report all close errors.
	for i, path := range []string{journal, ledger} {
		if len(path) > 4096 || !filepath.IsAbs(path) || path == "/" || filepath.Clean(path) != path || !utf8.ValidString(path) || strings.IndexFunc(path, func(r rune) bool { return r < 32 || r == 127 }) >= 0 {
			return ErrStateDirectory
		}
		a := &anchors[i]
		a.path, a.name = filepath.Dir(path), filepath.Base(path)
		var e error
		a.parent, e = openFreshExecutionParent(a.path)
		if e != nil {
			return e
		}
		if unix.Fstat(int(a.parent.Fd()), &a.parentIdentity) != nil {
			return ErrStateDirectory
		}
		a.backing, e = propertyStateFilesystem(int(a.parent.Fd()))
		if e != nil {
			return e
		}
		var named unix.Stat_t
		if e = unix.Fstatat(int(a.parent.Fd()), a.name, &named, unix.AT_SYMLINK_NOFOLLOW); e != unix.ENOENT {
			return ErrDenied
		}
	}
	created, e := createFreshExecutionState(ctx, "history-journal", &anchors[0], nil)
	if e != nil {
		return e
	}
	// This creation lease has published no records. Open the private store before
	// acquiring the ledger; its own absent-journal read supplies initialization.
	if e = created.Close(); e != nil {
		return e
	}
	store, e := openExecutionJournalStore(journal)
	if e != nil {
		return e
	}
	pair := &ExecutionDomainLeases{native: &executionDomainLeaseNative{journal: store}}
	pair.origin = pair
	defer func() { result = errors.Join(result, pair.Close()) }()
	if e = anchors[0].inspectLocked(store.lease); e != nil {
		return e
	}
	state, e := createFreshExecutionState(ctx, "history-ledger", &anchors[1], nil)
	if e != nil {
		return e
	}
	pair.native.ledger = state
	for _, policy := range policies {
		if e = policyHistoryFixtureGuard(ctx); e != nil {
			return e
		}
		if e = state.PublishOwnership(policy, 0); e != nil {
			return e
		}
	}
	for _, data := range records {
		job, e := decodeCatalogJob(data)
		if e != nil {
			return e
		}
		prop, pe := DecodePropertyJob(data)
		for i := range job.History {
			if e = policyHistoryFixtureGuard(ctx); e != nil {
				return e
			}
			prefix := job
			prefix.History = append([]JobTransition(nil), job.History[:i+1]...)
			if pe == nil {
				bound, e := BindPropertyJob(prefix, prop.Intent())
				if e != nil {
					return e
				}
				if e = state.PublishPropertyJob(bound, uint64(i)); e != nil {
					return e
				}
			} else if e = state.PublishJob(prefix, uint64(i)); e != nil {
				return e
			}
		}
	}
	if e = verifyPolicyHistoryFixtureLedger(ctx, state, policies, records); e != nil {
		return e
	}
	var identities [32]byte
	if _, e = rand.Read(identities[:]); e != nil {
		return e
	}
	if bytes.Equal(identities[:16], identities[16:]) {
		return ErrDenied
	}
	installation, owner := hex.EncodeToString(identities[:16]), hex.EncodeToString(identities[16:])
	raw, e := boot(ctx)
	if e != nil {
		return e
	}
	got, e := pair.ObserveSystem(ctx, installation, read, system)
	if e != nil {
		return e
	}
	if got.journalPresent || !got.systemObserved {
		return ErrDrift
	}
	record := executionJournal{Version: 1, Kind: "execution-journal", Generation: 1, Binding: got.binding, Owner: executionJournalOwner{ID: owner, Boot: hex.EncodeToString(raw[:]), State: "active"}, Census: got.census}
	if e = store.initialize(record, nil); e != nil {
		return e
	}
	record.Generation++
	record.Owner.State = "closed"
	if e = store.publish(record, nil); e != nil {
		return e
	}
	after, e := pair.ObserveSystem(ctx, installation, read, system)
	if e != nil {
		return e
	}
	again, e := boot(ctx)
	if e != nil {
		return e
	}
	if raw != again || after.journal != record || after.census != got.census || !after.systemObserved {
		return ErrDrift
	}
	if e = verifyPolicyHistoryFixtureLedger(ctx, state, policies, records); e != nil {
		return e
	}
	return policyHistoryFixtureGuard(ctx)
}
