//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"testing"
	"testing/fstest"
)

func kernelImageFiles() fstest.MapFS {
	return fstest.MapFS{
		"boot/defaults/loader.conf": {Data: []byte("kernel=\"kernel\"\t# standard\nbootfile=kernel\n")},
		"boot/loader.conf":          {Data: []byte("#kernel=alternate\n")},
		"boot/kernel/kernel":        {Data: []byte("prefix@(#)FreeBSD 15.1-RELEASE-p3 GENERIC\x00")},
		"usr/bin/what":              {Data: []byte("utility")},
	}
}

func TestKernelImageSelectionAndDrift(t *testing.T) {
	files := kernelImageFiles()
	first, err := inspectKernelImage(files)
	if err != nil || first.offset != 6 || first.size != len(files["boot/kernel/kernel"].Data) {
		t.Fatal(first, err)
	}
	for _, name := range []string{"boot/loader.conf", "boot/kernel/kernel", "usr/bin/what"} {
		changed := kernelImageFiles()
		changed[name].Data = append(changed[name].Data, 'X')
		if next, err := inspectKernelImage(changed); err != nil || next == first {
			t.Fatal("undetected change", name, err)
		}
	}
	for _, assignment := range []string{"kernel=kernel.old", "bootfile=\"other\"", "LOADER_DIR=/other", "PATH=/other", "kernel=kernel/../other", "bootfile=other\nbootfile=kernel", "kernel=other\x00"} {
		for _, name := range []string{"boot/defaults/loader.conf", "boot/loader.conf", "boot/loader.conf.local"} {
			files := kernelImageFiles()
			files[name] = &fstest.MapFile{Data: []byte(assignment)}
			if _, err := inspectKernelImage(files); err == nil {
				t.Fatal("accepted loader override", name, assignment)
			}
		}
	}
}

func TestKernelImageRejectsMissingOrWrongEvidence(t *testing.T) {
	for _, name := range []string{"boot/defaults/loader.conf", "boot/kernel/kernel", "usr/bin/what"} {
		files := kernelImageFiles()
		delete(files, name)
		if _, err := inspectKernelImage(files); err == nil {
			t.Fatal("accepted missing", name)
		}
	}
	for _, data := range []string{"", "no marker", "@(#)FreeBSD 15.1-RELEASE-p30 GENERIC", "@(#)other\x00@(#)FreeBSD 15.1-RELEASE-p3 GENERIC"} {
		files := kernelImageFiles()
		files["boot/kernel/kernel"].Data = []byte(data)
		if _, err := inspectKernelImage(files); err == nil {
			t.Fatal("accepted incompatible image")
		}
	}
	files := kernelImageFiles()
	files["boot/loader.conf"].Data = make([]byte, 1<<20+1)
	if _, err := inspectKernelImage(files); err == nil {
		t.Fatal("accepted oversized configuration")
	}
}
