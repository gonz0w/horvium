//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"io"
	"slices"
)

const tupleInstalled = "/bin/freebsd-version"
const whatInstalled = "/boot/kernel/kernel"

func tupleArgs(args []string) bool {
	return slices.Equal(args, []string{"tuple", "65536", whatInstalled})
}

func tupleStream(ctx context.Context, f io.ReadCloser, out io.Writer) int {
	return boundedWhatStream(ctx, f, out, 65536, whatBudget)
}

func tupleMatches(out readOutput, want string) bool {
	return out.consumed == len(out.data) && string(out.data) == want
}

// Round zero checks each command without recording a timing. Every later
// round measures all three commands under the same owner and deadline.
func collectVersionTuples(ctx context.Context, control, candidate string,
	read func(context.Context, string, []string, int) (readOutput, error),
	emit func(int, byte, [4]int64)) error {
	const line = "15.1-RELEASE-p3\n"
	for round, order := range []string{"ABC", "ABC", "ACB", "BAC", "BCA", "CAB", "CBA"} {
		for i := range len(order) {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			arm := order[i]
			path, args := tupleInstalled, []string{"-kru"}
			if arm != 'A' {
				script := control
				if arm == 'C' {
					script = candidate
				}
				path, args = "/bin/sh", []string{"-o", "pipefail", script, "-kru"}
			}
			c := ctx
			var row [4]int64
			if round > 0 {
				c = context.WithValue(ctx, cpuKey{}, &row)
			}
			out, err := read(c, path, args, whatBudget)
			if err != nil {
				return err
			}
			if ctx.Err() != nil || !tupleMatches(out, line+line+line) {
				return errVersionComponents
			}
			if round > 0 {
				if row[0] != 1 || row[1] <= 0 || row[2] < 0 || row[3] < 0 {
					return errVersionComponents
				}
				emit(round, arm, row)
			}
		}
	}
	return nil
}
