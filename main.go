package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "jmerge:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("jmerge", flag.ContinueOnError)
	fs.SetOutput(stderr)
	key := fs.String("key", "id", "field holding the merge key; dotted paths allowed")
	timeField := fs.String("time-field", "updated_at", "RFC3339 field that decides the newest record; empty disables")
	sorted := fs.Bool("sort", false, "emit records sorted by key")
	showStats := fs.Bool("stats", false, "print merge counters to stderr")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return errors.New("no input files given")
	}
	files, err := expand(fs.Args())
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return errors.New("no files matched the given patterns")
	}
	m := NewMerger(*key, *timeField)
	for _, path := range files {
		if err := mergeFile(m, path, stderr); err != nil {
			return err
		}
	}
	if err := m.WriteTo(stdout, *sorted); err != nil {
		return err
	}
	if *showStats {
		s := m.Stats
		fmt.Fprintf(stderr, "lines=%d kept=%d replaced=%d invalid=%d no_key=%d\n",
			s.Lines, s.Kept, s.Replaced, s.Invalid, s.NoKey)
	}
	return nil
}

// expand turns the positional arguments into a file list, expanding glob
// patterns with filepath.Glob so shells that do not glob still work.
func expand(patterns []string) ([]string, error) {
	var files []string
	for _, pattern := range patterns {
		if !strings.ContainsAny(pattern, "*?[") {
			files = append(files, pattern)
			continue
		}
		matches, err := filepath.Glob(pattern)
		if err != nil {
			return nil, fmt.Errorf("bad pattern %q: %w", pattern, err)
		}
		files = append(files, matches...)
	}
	return files, nil
}

// mergeFile streams one shard into the merger, reporting bad lines with their
// file and line number instead of failing the whole merge.
func mergeFile(m *Merger, path string, stderr io.Writer) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	line := 0
	err = eachLine(f, func(raw []byte) error {
		line++
		if err := m.AddLine(raw); err != nil {
			fmt.Fprintf(stderr, "%s:%d: %v\n", path, line, err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
