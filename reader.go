package main

import (
	"bufio"
	"bytes"
	"io"
)

// maxLineBytes bounds a single JSONL line; 8 MiB covers large embedded
// payloads while still failing fast on binary input.
const maxLineBytes = 8 << 20

// eachLine calls fn for every non-blank line in r and stops at the first
// error returned by fn.
func eachLine(r io.Reader, fn func(line []byte) error) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), maxLineBytes)
	for sc.Scan() {
		line := sc.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		if err := fn(line); err != nil {
			return err
		}
	}
	return sc.Err()
}
