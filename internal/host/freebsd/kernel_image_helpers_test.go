//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"io/fs"
	"regexp"
)

type kernelImage struct {
	size, offset int
	image, what  [32]byte
	loader       [3][32]byte
}

// This fixture accepts only the pinned script's default path. It never
// executes configuration or constructs a command from the file contents.
var defaultKernelSetting = regexp.MustCompile(`^(kernel|bootfile)=("kernel"|kernel)[ \t]*(#.*)?$`)

func defaultKernelLoader(data []byte) bool {
	if bytes.IndexByte(data, 0) >= 0 {
		return false
	}
	for line := range bytes.SplitSeq(data, []byte{'\n'}) {
		key, _, set := bytes.Cut(line, []byte{'='})
		if !set {
			continue
		}
		switch string(key) {
		case "kernel", "bootfile":
			if !defaultKernelSetting.Match(line) {
				return false
			}
		case "LOADER_DIR", "PATH", "IFS":
			return false
		}
	}
	return true
}

func kernelFile(root fs.FS, name string, limit int64) ([]byte, error) {
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() < 0 || info.Size() > limit {
		return nil, errVersionComponents
	}
	data := make([]byte, info.Size())
	if _, err := io.ReadFull(file, data); err != nil {
		return nil, errVersionComponents
	}
	return data, nil
}

func inspectKernelImage(root fs.FS) (kernelImage, error) {
	var result kernelImage
	for i, name := range []string{"boot/defaults/loader.conf", "boot/loader.conf", "boot/loader.conf.local"} {
		data, err := kernelFile(root, name, 1<<20)
		if i > 0 && errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil || !defaultKernelLoader(data) {
			return kernelImage{}, errVersionComponents
		}
		result.loader[i] = sha256.Sum256(data)
	}
	what, err := kernelFile(root, "usr/bin/what", 4<<20)
	if err != nil || len(what) == 0 {
		return kernelImage{}, errVersionComponents
	}
	result.what = sha256.Sum256(what)
	image, err := kernelFile(root, "boot/kernel/kernel", 128<<20)
	if err != nil {
		return kernelImage{}, errVersionComponents
	}
	result.offset = bytes.Index(image, []byte("@(#)"))
	if result.offset < 0 || !bytes.HasPrefix(image[result.offset:], []byte("@(#)FreeBSD 15.1-RELEASE-p3 ")) {
		return kernelImage{}, errVersionComponents
	}
	result.size = len(image)
	result.image = sha256.Sum256(image)
	return result, nil
}
