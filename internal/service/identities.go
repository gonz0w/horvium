// SPDX-License-Identifier: BSD-3-Clause
package service

import (
	"context"

	"github.com/gonz0w/horvium/internal/sharing"
)

func localDirectory(ctx context.Context, read func(string) (string, error)) (sharing.LocalDirectory, error) {
	// Repeat the complete pair to detect changes across the two reads.
	// This is observation only, never an atomic authority for a grant.
	var pair [2]string
	for pass := 0; pass < 2; pass++ {
		for i, name := range [...]string{"passwd", "group"} {
			if err := ctx.Err(); err != nil {
				return sharing.LocalDirectory{}, err
			}
			data, err := read(name)
			if err != nil || (pass > 0 && data != pair[i]) {
				return sharing.LocalDirectory{}, ErrRuntime
			}
			pair[i] = data
		}
	}
	if err := ctx.Err(); err != nil {
		return sharing.LocalDirectory{}, err
	}
	return sharing.ParseLocalDirectory(pair[0], pair[1])
}
