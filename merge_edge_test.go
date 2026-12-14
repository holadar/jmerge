package main

import "testing"

func TestEmptyKeyRejected(t *testing.T) {
	m := NewMerger("id", "")
	if err := m.AddLine([]byte(`{"id":""}`)); err != ErrNoKey {
		t.Fatalf("err = %v, want ErrNoKey", err)
	}
	if got := len(m.Records(false)); got != 0 {
		t.Fatalf("kept %d records, want 0", got)
	}
}

func TestReplacedCounterTracksOverwrites(t *testing.T) {
	m := NewMerger("id", "updated_at")
	lines := []string{
		`{"id":"x","updated_at":"2024-01-01T00:00:00Z"}`,
		`{"id":"x","updated_at":"2024-05-01T00:00:00Z"}`,
		`{"id":"x","updated_at":"2024-03-01T00:00:00Z"}`,
	}
	for _, line := range lines {
		if err := m.AddLine([]byte(line)); err != nil {
			t.Fatalf("AddLine: %v", err)
		}
	}
	if m.Stats.Replaced != 1 {
		t.Fatalf("replaced = %d, want 1", m.Stats.Replaced)
	}
}
