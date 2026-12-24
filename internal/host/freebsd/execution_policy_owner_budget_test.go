// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

// Portable test-only support for the single-policy disposable owner fixture.
func policyOwnerChildBudget(mode string) (time.Duration, error) {
	switch mode {
	case "clean", "clean-again":
		return 330 * time.Second, nil
	case "legacy", "member", "scope", "missing-pool", "late", "uid":
		return 150 * time.Second, nil
	default:
		return 0, errors.New("unknown owner fixture child")
	}
}

func policyOwnerWorkBudget(kind, group string, modes []string) (time.Duration, error) {
	if kind != "ufs" && kind != "zfs" {
		return 0, errors.New("unknown owner fixture filesystem")
	}
	var want []string
	switch group {
	case "lifecycle":
		want = []string{"clean", "clean-again"}
	case "revocation":
		want = []string{"late", "uid"}
	case "denial":
		want = []string{"legacy", "member", "scope", "missing-pool"}
	default:
		return 0, errors.New("unknown owner fixture group")
	}
	if !slices.Equal(modes, want) {
		return 0, errors.New("owner fixture modes do not match group")
	}
	if group == "lifecycle" {
		return 900 * time.Second, nil
	}
	return 8 * time.Minute, nil
}

func policyOwnerWorkContext(parent context.Context, kind, group string, modes []string) (context.Context, context.CancelFunc, error) {
	budget, err := policyOwnerWorkBudget(kind, group, modes)
	if err != nil {
		return nil, nil, err
	}
	if parent == nil {
		return nil, nil, errors.New("missing owner fixture parent")
	}
	if err = parent.Err(); err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(parent, budget)
	return ctx, cancel, nil
}

func policyOwnerChildContext(parent context.Context, original time.Time) (context.Context, error) {
	if parent == nil || original.IsZero() {
		return nil, errors.New("missing owner fixture deadline")
	}
	if err := parent.Err(); err != nil {
		return nil, err
	}
	deadline, ok := parent.Deadline()
	if !ok || !deadline.Equal(original) {
		return nil, errors.New("owner fixture deadline changed")
	}
	return parent, nil
}

func policyOwnerChildBudgetValid(mode, timeoutFlag string, deadline, now time.Time) bool {
	want, err := policyOwnerChildBudget(mode)
	if err != nil {
		return false
	}
	budget, err := time.ParseDuration(timeoutFlag)
	return err == nil && budget == want && !deadline.IsZero() && deadline.After(now) && deadline.Sub(now) <= budget
}

func TestPolicyOwnerChildBudgets(t *testing.T) {
	for _, mode := range []string{"clean", "clean-again"} {
		budget, err := policyOwnerChildBudget(mode)
		if err != nil || budget != 330*time.Second || budget < (120+90+90)*time.Second+30*time.Second {
			t.Errorf("%s cannot contain the three independent caller budgets and fixture work: %s, %v", mode, budget, err)
		}
	}
	for _, mode := range []string{"legacy", "member", "scope", "missing-pool", "late", "uid"} {
		if budget, err := policyOwnerChildBudget(mode); err != nil || budget != 150*time.Second {
			t.Errorf("%s must retain the original child bound: %s, %v", mode, budget, err)
		}
	}
	for _, mode := range []string{"", "first", "restart", "CLEAN", "clean-again-again"} {
		if budget, err := policyOwnerChildBudget(mode); err == nil || budget != 0 {
			t.Errorf("unknown mode %q grants a child budget", mode)
		}
	}
}

func TestPolicyOwnerWorkBudgets(t *testing.T) {
	for _, kind := range []string{"ufs", "zfs"} {
		for _, tc := range []struct {
			group string
			modes []string
			want  time.Duration
		}{
			{"lifecycle", []string{"clean", "clean-again"}, 900 * time.Second},
			{"revocation", []string{"late", "uid"}, 480 * time.Second},
			{"denial", []string{"legacy", "member", "scope", "missing-pool"}, 480 * time.Second},
		} {
			t.Run(kind+"/"+tc.group, func(t *testing.T) {
				start := time.Now()
				ctx, stop, err := policyOwnerWorkContext(context.Background(), kind, tc.group, tc.modes)
				end := time.Now()
				if err != nil || ctx == nil || stop == nil {
					t.Fatal("fixed parent context", err)
				}
				defer stop()
				deadline, ok := ctx.Deadline()
				if !ok || deadline.Before(start.Add(tc.want)) || deadline.After(end.Add(tc.want)) {
					t.Fatalf("wrong parent deadline for %s", tc.group)
				}
				for range tc.modes {
					child, err := policyOwnerChildContext(ctx, deadline)
					if err != nil || child != ctx {
						t.Fatal("the child command must use the original context", err)
					}
					actual, bounded := child.Deadline()
					if !bounded || !actual.Equal(deadline) {
						t.Fatal("each child must retain the original parent deadline")
					}
				}
				stop()
				if !errors.Is(ctx.Err(), context.Canceled) {
					t.Fatal("work must retire on cancellation")
				}
				if child, err := policyOwnerChildContext(ctx, deadline); err == nil || child != nil {
					t.Fatal("another child cannot renew cancelled work")
				}
			})
		}
	}
}

func TestPolicyOwnerChildRejectsChangedDeadline(t *testing.T) {
	ctx, stop, err := policyOwnerWorkContext(context.Background(), "ufs", "lifecycle", []string{"clean", "clean-again"})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	deadline, _ := ctx.Deadline()
	for _, tc := range []struct {
		parent   context.Context
		original time.Time
	}{
		{nil, deadline}, {context.Background(), deadline}, {ctx, time.Time{}}, {ctx, deadline.Add(time.Second)}, {ctx, deadline.Add(-time.Second)},
	} {
		if child, err := policyOwnerChildContext(tc.parent, tc.original); err == nil || child != nil {
			t.Fatal("missing or changed work deadline grants a child context")
		}
	}
}

func TestPolicyOwnerChildEnforcesModeBudget(t *testing.T) {
	now := time.Now()
	for _, mode := range []string{"clean", "clean-again", "legacy", "member", "scope", "missing-pool", "late", "uid"} {
		budget, err := policyOwnerChildBudget(mode)
		if err != nil {
			t.Fatal(err)
		}
		if !policyOwnerChildBudgetValid(mode, budget.String(), now.Add(budget-time.Second), now) {
			t.Fatal("correct child mode and remaining deadline rejected", mode)
		}
		for _, tc := range []struct {
			flag     string
			deadline time.Time
		}{
			{(budget + time.Second).String(), now.Add(time.Second)},
			{(budget - time.Second).String(), now.Add(time.Second)},
			{"bad", now.Add(time.Second)},
			{budget.String(), time.Time{}}, {budget.String(), now},
			{budget.String(), now.Add(budget + time.Second)},
		} {
			if policyOwnerChildBudgetValid(mode, tc.flag, tc.deadline, now) {
				t.Fatal("wrong child budget or deadline accepted", mode, tc)
			}
		}
	}
	if policyOwnerChildBudgetValid("unknown", "150s", now.Add(time.Second), now) {
		t.Fatal("unknown mode accepted")
	}
}

func TestPolicyOwnerWorkRejectsMismatches(t *testing.T) {
	for _, tc := range []struct {
		kind, group string
		modes       []string
	}{
		{"", "lifecycle", []string{"clean", "clean-again"}},
		{"UFS", "lifecycle", []string{"clean", "clean-again"}},
		{"ufs", "unknown", []string{"clean", "clean-again"}},
		{"ufs", "lifecycle", nil},
		{"ufs", "lifecycle", []string{"clean"}},
		{"ufs", "lifecycle", []string{"clean-again", "clean"}},
		{"ufs", "lifecycle", []string{"clean", "clean-again", "clean"}},
		{"zfs", "lifecycle", []string{"late", "uid"}},
		{"zfs", "revocation", []string{"clean", "clean-again"}},
		{"zfs", "denial", []string{"legacy", "member", "scope", "uid"}},
	} {
		if budget, err := policyOwnerWorkBudget(tc.kind, tc.group, tc.modes); err == nil || budget != 0 {
			t.Errorf("mismatched fixture grants a budget: %+v", tc)
		}
		if ctx, stop, err := policyOwnerWorkContext(context.Background(), tc.kind, tc.group, tc.modes); err == nil || ctx != nil || stop != nil {
			t.Errorf("mismatched fixture grants a context: %+v", tc)
		}
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, parent := range []context.Context{nil, cancelled} {
		if ctx, stop, err := policyOwnerWorkContext(parent, "ufs", "lifecycle", []string{"clean", "clean-again"}); err == nil || ctx != nil || stop != nil {
			t.Fatal("invalid caller grants a work context")
		}
	}
	parentDeadline := time.Now().Add(time.Minute)
	parent, cancel := context.WithDeadline(context.Background(), parentDeadline)
	defer cancel()
	ctx, stop, err := policyOwnerWorkContext(parent, "ufs", "lifecycle", []string{"clean", "clean-again"})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	deadline, ok := ctx.Deadline()
	if !ok || !deadline.Equal(parentDeadline) {
		t.Fatal("an earlier original parent deadline must not be extended")
	}
	cancel()
	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatal("original parent cancellation must propagate")
	}
}
