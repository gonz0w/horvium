//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestWhatBlockBytes(t *testing.T) {
	type byteCase struct {
		name, input, output string
		found               bool
	}
	cases := []byteCase{
		{"empty", "", "", false},
		{"absent", "binary\x00text", "", false},
		{"partial-at", "@", "", false},
		{"partial-open", "@(", "", false},
		{"partial-hash", "@(#", "", false},
		{"empty-eof", "@(#)", "\n", true},
		{"plain-eof", "@(#)release", "release\n", true},
		{"overlap-at", "@@(#)A", "A\n", true},
		{"overlap-partial", "@(#@(#)A", "A\n", true},
		{"binary-prefix", "@\x00@(#)B\x00tail", "B\n", true},
		{"carriage-tab-high", "@(#)A\r\t\x80\xffB\n", "A\r\t\x80\xffB\n", true},
		{"embedded-marker", "@(#)A@(#)B", "A@(#)B\n", true},
		{"first-non-release", "@(#)other\x00@(#)FreeBSD 15.1-RELEASE-p3 test\n", "other\n", true},
		{"first-empty", "@(#)\x00@(#)later\n", "\n", true},
		{"later-partial", "@(#)first\n@(#", "first\n", true},
	}
	for _, terminator := range []byte{0, '"', '>', '\\', '\n'} {
		cases = append(cases,
			byteCase{fmt.Sprintf("empty-terminator-%02x", terminator), "@(#)" + string(terminator) + "tail", "\n", true},
			byteCase{fmt.Sprintf("terminator-%02x", terminator), "@(#)AB" + string(terminator) + "tail", "AB\n", true},
		)
	}
	var binary []byte
	for value := 0; value < 256; value++ {
		if !bytes.ContainsRune([]byte{0, '"', '>', '\\', '\n'}, rune(value)) {
			binary = append(binary, byte(value))
		}
	}
	cases = append(cases, byteCase{"binary-payload", "\x00@(#)" + string(binary) + "\x00ignored", string(binary) + "\n", true})
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			for _, block := range []int{1, 2, 3, 4, 5, 7, 16, 64, 1024, 65536} {
				for _, short := range []int{1, 2, 3, 7, 65536} {
					reader := &whatShortReader{source: strings.NewReader(item.input), width: short}
					got, found, err := scanWhatBlock(context.Background(), reader, block, 8192)
					if err != nil || found != item.found || string(got) != item.output {
						t.Fatalf("block %d short %d: output %q, found %t, error %v", block, short, got, found, err)
					}
				}
			}
		})
	}
}

func TestWhatBlockBoundaries(t *testing.T) {
	for block := 1; block <= 32; block++ {
		for prefix := 0; prefix <= block+3; prefix++ {
			input := strings.Repeat("x", prefix) + "@@(#@(#)" + strings.Repeat("a", 3*block+17) + "\x00@(#)later"
			want := strings.Repeat("a", 3*block+17) + "\n"
			got, found, err := scanWhatBlock(context.Background(), strings.NewReader(input), block, 8192)
			if err != nil || !found || string(got) != want {
				t.Fatalf("block %d prefix %d: output %q, found %t, error %v", block, prefix, got, found, err)
			}
		}
		for _, terminator := range []byte{0, '"', '>', '\\', '\n'} {
			for _, position := range []int{block - 1, block, block + 1, 2*block - 1, 2 * block} {
				input := "@(#)" + strings.Repeat("p", position) + string(terminator) + "tail"
				got, found, err := scanWhatBlock(context.Background(), strings.NewReader(input), block, 8192)
				if err != nil || !found || string(got) != strings.Repeat("p", position)+"\n" {
					t.Fatalf("block %d terminator %02x position %d: output %q, found %t, error %v", block, terminator, position, got, found, err)
				}
			}
		}
	}
}

func TestWhatBlockOutputLimit(t *testing.T) {
	for _, size := range []int{4095, 4096, 4097} {
		for _, ending := range []string{"", "\x00tail"} {
			for _, block := range []int{1, 3, 1024, 65536} {
				input := "@(#)" + strings.Repeat("p", size-1) + ending
				got, found, err := scanWhatBlock(context.Background(), strings.NewReader(input), block, 4096)
				if size > 4096 {
					if !errors.Is(err, ErrLimit) || found || got != nil {
						t.Fatalf("size %d block %d: overflow published %q, %t, %v", size, block, got, found, err)
					}
				} else if err != nil || !found || string(got) != strings.Repeat("p", size-1)+"\n" {
					t.Fatalf("size %d block %d: output %q, found %t, error %v", size, block, got, found, err)
				}
			}
		}
	}
	for _, input := range []string{"@(#)", "@(#)\n"} {
		got, found, err := scanWhatBlock(context.Background(), strings.NewReader(input), 1, 1)
		if err != nil || !found || string(got) != "\n" {
			t.Fatalf("empty payload at smallest limit: output %q, found %t, error %v", got, found, err)
		}
	}
	for _, options := range [][2]int{{0, 1}, {-1, 1}, {65537, 1}, {1, 0}, {1, -1}, {1, 8193}} {
		reader := &whatScriptReader{steps: []whatReadStep{{data: "@(#)x", err: io.EOF}}}
		got, found, err := scanWhatBlock(context.Background(), reader, options[0], options[1])
		if !errors.Is(err, ErrLimit) || found || got != nil || reader.calls != 0 {
			t.Fatalf("invalid options %v: output %q, found %t, error %v, reads %d", options, got, found, err, reader.calls)
		}
	}
}

func TestWhatBlockReadFailures(t *testing.T) {
	fault := errors.New("injected read failure")
	for _, item := range []struct {
		name  string
		steps []whatReadStep
	}{
		{"before-marker", []whatReadStep{{data: "prefix", err: fault}}},
		{"during-marker", []whatReadStep{{data: "@("}, {data: "#", err: fault}}},
		{"after-marker", []whatReadStep{{data: "@(#)"}, {err: fault}}},
		{"during-payload", []whatReadStep{{data: "@(#)part"}, {data: "ial", err: fault}}},
		{"with-terminator", []whatReadStep{{data: "@(#)partial\n", err: fault}}},
	} {
		t.Run(item.name, func(t *testing.T) {
			reader := &whatScriptReader{steps: item.steps}
			got, found, err := scanWhatBlock(context.Background(), reader, 64, 8192)
			if !errors.Is(err, fault) || found || got != nil || reader.calls != len(item.steps) {
				t.Fatalf("read error published %q, %t, %v after %d reads", got, found, err, reader.calls)
			}
		})
	}
	for _, input := range []string{"", "@(#", "@(#)", "@(#)payload", "@(#)payload\nignored"} {
		reader := &whatScriptReader{steps: []whatReadStep{{data: input, err: io.EOF}}}
		got, found, err := scanWhatBlock(context.Background(), reader, 64, 8192)
		want := map[string]string{"@(#)": "\n", "@(#)payload": "payload\n", "@(#)payload\nignored": "payload\n"}[input]
		if err != nil || found != (want != "") || string(got) != want || reader.calls != 1 {
			t.Fatalf("data and EOF %q: output %q, found %t, error %v after %d reads", input, got, found, err, reader.calls)
		}
	}
	reader := &whatScriptReader{steps: []whatReadStep{{data: "@(#)complete\n"}, {err: fault}}}
	got, found, err := scanWhatBlock(context.Background(), reader, 64, 8192)
	if err != nil || !found || string(got) != "complete\n" || reader.calls != 1 {
		t.Fatalf("completed result read again: output %q, found %t, error %v, reads %d", got, found, err, reader.calls)
	}
	for _, count := range []int{-1, 65} {
		got, found, err := scanWhatBlock(context.Background(), whatCountReader(count), 64, 8192)
		if !errors.Is(err, errWhatBlockRead) || found || got != nil {
			t.Fatalf("invalid read count %d: output %q, found %t, error %v", count, got, found, err)
		}
	}
}

func TestWhatBlockCancellationAndStall(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	reader := &whatScriptReader{steps: []whatReadStep{{data: "@(#)value\n"}}}
	got, found, err := scanWhatBlock(ctx, reader, 64, 8192)
	if !errors.Is(err, context.Canceled) || found || got != nil || reader.calls != 0 {
		t.Fatalf("cancelled entry: output %q, found %t, error %v, reads %d", got, found, err, reader.calls)
	}
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	reader = &whatScriptReader{steps: []whatReadStep{{data: "@(#)part"}, {data: "ial\n"}}, before: func(call int) {
		if call == 2 {
			cancel()
		}
	}}
	got, found, err = scanWhatBlock(ctx, reader, 64, 8192)
	if !errors.Is(err, context.Canceled) || found || got != nil || reader.calls != 2 {
		t.Fatalf("cancelled read published %q, %t, %v after %d reads", got, found, err, reader.calls)
	}
	reader = &whatScriptReader{}
	got, found, err = scanWhatBlock(context.Background(), reader, 64, 8192)
	if !errors.Is(err, io.ErrNoProgress) || found || got != nil || reader.calls > 100 || reader.calls < 1 {
		t.Fatalf("stalled reader: output %q, found %t, error %v, reads %d", got, found, err, reader.calls)
	}
	reader = &whatScriptReader{steps: []whatReadStep{{}, {}, {data: "@("}, {}, {data: "#)value\n"}}}
	got, found, err = scanWhatBlock(context.Background(), reader, 64, 8192)
	if err != nil || !found || string(got) != "value\n" || reader.calls != 5 {
		t.Fatalf("temporary zero reads: output %q, found %t, error %v, reads %d", got, found, err, reader.calls)
	}
}

type whatShortReader struct {
	source io.Reader
	width  int
}

type whatCountReader int

func (reader whatCountReader) Read([]byte) (int, error) {
	return int(reader), nil
}

func (reader *whatShortReader) Read(data []byte) (int, error) {
	if len(data) > reader.width {
		data = data[:reader.width]
	}
	return reader.source.Read(data)
}

type whatReadStep struct {
	data string
	err  error
}

type whatScriptReader struct {
	steps  []whatReadStep
	calls  int
	before func(int)
}

func (reader *whatScriptReader) Read(data []byte) (int, error) {
	reader.calls++
	if reader.before != nil {
		reader.before(reader.calls)
	}
	if len(reader.steps) == 0 {
		return 0, nil
	}
	step := reader.steps[0]
	n := copy(data, step.data)
	if n < len(step.data) {
		reader.steps[0].data = step.data[n:]
		return n, nil
	}
	reader.steps = reader.steps[1:]
	return n, step.err
}
