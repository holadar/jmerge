package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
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
	key := fs.String("key", "id", "field holding the merge key")
	timeField := fs.String("time-field", "updated_at", "RFC3339 field that decides the newest record")
	sorted := fs.Bool("sort", false, "emit records sorted by key")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return errors.New("no input files given")
	}
	m := NewMerger(*key, *timeField)
	for _, path := range fs.Args() {
		if err := mergeFile(m, path, stderr); err != nil {
			return err
		}
	}
	return m.WriteTo(stdout, *sorted)
}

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
