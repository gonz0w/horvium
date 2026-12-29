// SPDX-License-Identifier: BSD-3-Clause
package service

import (
	"context"
	"testing"
)

func TestLocalDirectoryRead(t *testing.T) {
	files := map[string]string{"passwd": "reader:*:1001:2001::/nonexistent:/usr/sbin/nologin\n", "group": "files:*:2001:\n"}
	for _, change := range []string{"", "passwd", "group", "cancel"} {
		ctx, cancel := context.WithCancel(context.Background())
		counts := map[string]int{}
		d, err := localDirectory(ctx, func(name string) (string, error) {
			counts[name]++
			data, ok := files[name]
			if !ok {
				t.Fatal("unexpected file")
			}
			if change == "cancel" {
				cancel()
			}
			if change == name && counts[name] == 2 {
				return data + "\n", nil
			}
			return data, nil
		})
		cancel()
		if change == "" {
			if err != nil || len(d.Users) != 1 || len(d.Groups) != 1 || counts["passwd"] != 2 || counts["group"] != 2 {
				t.Fatal("stable public pair unavailable")
			}
		} else if err == nil || len(d.Users)+len(d.Groups) != 0 || (change == "cancel" && counts["group"] != 0) {
			t.Fatal("unstable or cancelled read", change)
		}
	}
}
