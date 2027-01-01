// SPDX-License-Identifier: BSD-3-Clause
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"path/filepath"

	"github.com/gonz0w/horvium/internal/service"
)

type shareInspector func(context.Context, string, string, string) (service.ShareRootReport, error)

// This local command has no endpoint, credential input or management session.
func runShareInspect(ctx context.Context, args []string, out io.Writer, inspect shareInspector) error {
	flags := flag.NewFlagSet("share-inspect", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var config, dataset, mount string
	once := func(dest *string) func(string) error {
		return func(value string) error {
			if *dest != "" || value == "" {
				return errInput
			}
			*dest = value
			return nil
		}
	}
	flags.Func("config", "absolute protected configuration path", once(&config))
	flags.Func("dataset", "exact ZFS filesystem name", once(&dataset))
	flags.Func("mount", "exact absolute mount point", once(&mount))
	if flags.Parse(args) != nil || flags.NArg() != 0 || flags.NFlag() != 3 || !filepath.IsAbs(config) || filepath.Clean(config) != config || !filepath.IsAbs(mount) || filepath.Clean(mount) != mount || mount == "/" {
		return errInput
	}
	report, err := inspect(ctx, config, dataset, mount)
	if err != nil {
		return err
	}
	data, err := json.Marshal(report)
	if err != nil {
		return errors.New("output unavailable")
	}
	data = append(data, '\n')
	if n, err := out.Write(data); err != nil || n != len(data) {
		return errors.New("output unavailable")
	}
	return nil
}
