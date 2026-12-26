//go:build freebsd && horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"runtime"
)

const zfsFilesParent = "/root/work/.tools"
const zfsFilesSource = "policy-startup-lifecycle-native.test"
const zfsFilesHelper = "what-differential-native.test"

func zfsNativeFilesIdentity() (string, error) {
	return zfsFilesIdentity(zfsFilesParent, zfsFilesSource, zfsFilesHelper, tupleInstalled,
		tupleScriptPins{tupleScriptSHA, tupleCandidateSHA}, func() (string, error) {
			image, err := tupleIdentity()
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%#v", image)))), nil
		})
}

func verifyZFSFiles(identity string) error {
	if len(identity) != 64 {
		return errTupleScripts
	}
	got, err := zfsNativeFilesIdentity()
	if err != nil || identity != got {
		return errTupleScripts
	}
	return nil
}

func withZFSFiles(ctx context.Context, run func(identity string) error) error {
	executable, err := os.Executable()
	if run == nil || os.Geteuid() != 0 || runtime.GOARCH != "amd64" || runtime.NumCPU() != 1 ||
		err != nil || executable != zfsFilesParent+"/"+zfsFilesSource {
		return errTupleScripts
	}
	return withZFSCopy(ctx, zfsFilesParent, zfsFilesSource, zfsFilesHelper, os.Getenv("HORVIUM_TEST_BINARY_SHA256"), func() error {
		return withTupleScripts(ctx, zfsFilesParent, tupleInstalled, func(control, candidate string) (result error) {
			if control != zfsFilesParent+"/tuple-control/freebsd-version" || candidate != zfsFilesParent+"/tuple-candidate/freebsd-version" {
				return errTupleScripts
			}
			identity, err := zfsNativeFilesIdentity()
			if err != nil {
				return err
			}
			returned := false
			defer func() {
				verification := verifyZFSFiles(identity)
				if !returned && verification != nil {
					panic(verification)
				}
				result = errors.Join(result, verification)
			}()
			result = run(identity)
			returned = true
			return result
		})
	})
}
