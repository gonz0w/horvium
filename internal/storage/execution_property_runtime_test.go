// SPDX-License-Identifier: BSD-3-Clause
package storage

import (
	"errors"
	"testing"
)

func TestExecutionRuntimeSinglePolicyScope(t *testing.T) {
	single := map[string][32]byte{"100": {1}}
	for _, tc := range []struct {
		selected    string
		digests     map[string][32]byte
		bindingOnly bool
	}{
		{"100", single, true},
		{"", single, false}, // Permit, publication, final authorization.
		{"100", nil, false},
		{"200", single, false},
		{"100", map[string][32]byte{"100": {1}, "200": {2}}, false},
		{"0100", map[string][32]byte{"0100": {1}}, false},
	} {
		if (runtimeInspection{tc.selected}).singlePolicy(tc.digests) != tc.bindingOnly {
			t.Fatalf("wrong scope for selection %q with %d policies", tc.selected, len(tc.digests))
		}
	}
}

func TestExecutionRuntimeWindowRequiresOriginalAcknowledgement(t *testing.T) {
	ack := executionJournalFixture()
	for _, cut := range []string{"none", "original", "journal", "ledger", "census", "generation", "boot", "job", "unconfirmed"} {
		t.Run(cut, func(t *testing.T) {
			original, current, binding, census := ack.Binding, ack, ack.Binding, ack.Census
			switch cut {
			case "original":
				original.Lock = ""
			case "journal":
				binding.JournalBacking = ""
			case "ledger":
				binding.LedgerBacking = ""
			case "census":
				census = ""
			case "generation":
				current.Generation++
			case "boot":
				current.Owner.Boot = ""
			case "job":
				current.Native = journalNativeFixture(ack)
			case "unconfirmed":
				current.Metadata = journalMetadataFixture(ack)
			}
			err := checkRuntimeWindow(original, ack, current, binding, census)
			if cut == "none" && err != nil || cut != "none" && !errors.Is(err, ErrDrift) {
				t.Fatal("unexpected joint inspection result", err)
			}
		})
	}
}

func TestExecutionRuntimeWindowRejectsTransientSystemDrift(t *testing.T) {
	b, id, catalog, first := executionSystemFixture(t)
	checked := 0
	check := func(current PoolSystemUse) error {
		checked++
		return checkExecutionSystemDomains(b, b, id, id, catalog, current)
	}
	if err := checkWindowSystem(first, first, check); err != nil || checked != 1 {
		t.Fatal(err, checked)
	}
	_, _, _, changed := executionSystemFixture(t)
	changed.system.Mounts[1].Target = "/other"
	if err := checkWindowSystem(first, changed, check); !errors.Is(err, ErrDrift) || checked != 1 {
		t.Fatal("policy capture with different system facts accepted", err, checked)
	}
	b.readonly = true
	if err := checkWindowSystem(first, first, check); err == nil || checked != 2 {
		t.Fatal("matching system census bypassed current mount checks", err, checked)
	}
}
