//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"context"
	"errors"
	"io"
)

var errWhatBlockRead = errors.New("invalid what fixture read")

// scanWhatBlock models one what -qs search on stable input. Its caller owns
// opening and closing a fresh file and guarding reads that may block. A read
// error withholds the result, including bytes returned alongside that error.
func scanWhatBlock(ctx context.Context, reader io.Reader, blockSize, limit int) ([]byte, bool, error) {
	if blockSize < 1 || blockSize > 65536 || limit < 1 || limit > 8192 {
		return nil, false, ErrLimit
	}
	buffer := make([]byte, blockSize+3)
	var line []byte
	tail, empty := 0, 0
	found := false
	for {
		if err := ctx.Err(); err != nil {
			return nil, false, err
		}
		n, readErr := reader.Read(buffer[tail : tail+blockSize])
		if n < 0 || n > blockSize {
			return nil, false, errWhatBlockRead
		}
		if err := ctx.Err(); err != nil {
			return nil, false, err
		}
		if readErr != nil && readErr != io.EOF {
			return nil, false, readErr
		}
		if n == 0 && readErr == nil {
			empty++
			if empty >= 100 {
				return nil, false, io.ErrNoProgress
			}
			continue
		}
		empty = 0
		data := buffer[:tail+n]
		if !found {
			marker := bytes.Index(data, []byte("@(#)"))
			if marker < 0 {
				if readErr == io.EOF {
					return nil, false, nil
				}
				tail = min(3, len(data))
				copy(buffer, data[len(data)-tail:])
				continue
			}
			found = true
			data = data[marker+4:]
		}
		tail = 0
		terminator := bytes.IndexAny(data, "\x00\">\\\n")
		if terminator >= 0 {
			data = data[:terminator]
		}
		if len(line)+len(data)+1 > limit {
			return nil, false, ErrLimit
		}
		line = append(line, data...)
		if terminator >= 0 || readErr == io.EOF {
			return append(line, '\n'), true, nil
		}
	}
}
