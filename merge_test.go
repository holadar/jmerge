package main

import (
	"bytes"
	"strings"
	"testing"
)

func feed(t *testing.T, m *Merger, lines ...string) {
	t.Helper()
	for _, line := range lines {
		_ = m.AddLine([]byte(line))
	}
}

func TestNewestTimestampWins(t *testing.T) {
	m := NewMerger("id", "updated_at")
	feed(t, m,
		`{"id":"a","updated_at":"2024-01-01T00:00:00Z","v":1}`,
		`{"id":"a","updated_at":"2024-03-01T00:00:00Z","v":3}`,
		`{"id":"a","updated_at":"2024-02-01T00:00:00Z","v":2}`,
	)
	recs := m.Records(false)
	if len(recs) != 1 {
		t.Fatalf("got %d records, want 1", len(recs))
	}
	if !strings.Contains(string(recs[0].Raw), `"v":3`) {
		t.Fatalf("kept %s, want v=3", recs[0].Raw)
	}
	if m.Stats.Kept != 1 || m.Stats.Replaced != 1 {
		t.Fatalf("stats = %+v", m.Stats)
	}
}

func TestLastLineWinsWithoutTimestamp(t *testing.T) {
	m := NewMerger("id", "")
	feed(t, m,
		`{"id":"b","v":1}`,
		`{"id":"b","v":2}`,
	)
	recs := m.Records(false)
	if len(recs) != 1 || !strings.Contains(string(recs[0].Raw), `"v":2`) {
		t.Fatalf("records = %v", recs)
	}
}

func TestDottedKeyPath(t *testing.T) {
	m := NewMerger("meta.id", "")
	feed(t, m, `{"meta":{"id":"c"},"v":1}`)
	recs := m.Records(false)
	if len(recs) != 1 || recs[0].Key != "c" {
		t.Fatalf("records = %v", recs)
	}
}

func TestInvalidAndMissingKeyCounted(t *testing.T) {
	m := NewMerger("id", "")
	feed(t, m,
		`not json`,
		`{"v":1}`,
		`{"id":"","v":2}`,
	)
	s := m.Stats
	if s.Invalid != 1 || s.NoKey != 2 || s.Kept != 0 {
		t.Fatalf("stats = %+v", s)
	}
}

func TestWriteToSorted(t *testing.T) {
	m := NewMerger("id", "")
	feed(t, m,
		`{"id":"z"}`,
		`{"id":"a"}`,
		`{"id":"m"}`,
	)
	var buf bytes.Buffer
	if err := m.WriteTo(&buf, true); err != nil {
		t.Fatalf("WriteTo: %v", err)
	}
	got := buf.String()
	want := "{\"id\":\"a\"}\n{\"id\":\"m\"}\n{\"id\":\"z\"}\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestEachLineSkipsBlanks(t *testing.T) {
	var seen []string
	err := eachLine(strings.NewReader("one\n\n  \ntwo\n"), func(line []byte) error {
		seen = append(seen, string(line))
		return nil
	})
	if err != nil {
		t.Fatalf("eachLine: %v", err)
	}
	if len(seen) != 2 || seen[0] != "one" || seen[1] != "two" {
		t.Fatalf("seen = %v", seen)
	}
}
