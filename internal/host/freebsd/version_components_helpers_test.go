//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"context"
	"errors"
)

type versionComponentSample struct {
	round int
	flags string
	cpu   [4]int64
}

var errVersionComponents = errors.New("version component diagnostic incomplete")

// One initial reference precedes the four balanced measurement rounds.
var versionComponentOrder = [4][4]string{
	{"-u", "-ru", "-kru", "-ku"},
	{"-ru", "-ku", "-u", "-kru"},
	{"-ku", "-kru", "-ru", "-u"},
	{"-kru", "-u", "-ku", "-ru"},
}

func collectVersionComponents(ctx context.Context, read func(context.Context, string) (readOutput, error), emit func(versionComponentSample)) error {
	var reference []byte
	collect := func(round int, flags string) error {
		if ctx.Err() != nil {
			return errVersionComponents
		}
		var cpu [4]int64
		out, err := read(context.WithValue(ctx, cpuKey{}, &cpu), flags)
		if err != nil || ctx.Err() != nil || out.consumed != len(out.data) || cpu[0] != 1 || cpu[1] <= 0 || cpu[2] < 0 || cpu[3] < 0 {
			return errVersionComponents
		}
		if round == 0 {
			if string(out.data) != "15.1-RELEASE-p3\n15.1-RELEASE-p3\n15.1-RELEASE-p3\n" {
				return errVersionComponents
			}
			reference = bytes.Clone(out.data)
		} else {
			lines := bytes.SplitAfter(reference, []byte{'\n'})
			var expected []byte
			switch flags {
			case "-u":
				expected = lines[2]
			case "-ru":
				expected = append(bytes.Clone(lines[1]), lines[2]...)
			case "-ku":
				expected = append(bytes.Clone(lines[0]), lines[2]...)
			case "-kru":
				expected = reference
			default:
				return errVersionComponents
			}
			if !bytes.Equal(out.data, expected) {
				return errVersionComponents
			}
		}
		emit(versionComponentSample{round: round, flags: flags, cpu: cpu})
		return nil
	}
	if err := collect(0, "-kru"); err != nil {
		return err
	}
	for round, order := range versionComponentOrder {
		for _, flags := range order {
			if err := collect(round+1, flags); err != nil {
				return err
			}
		}
	}
	return nil
}
