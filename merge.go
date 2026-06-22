package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"
)

// Record is one JSONL object kept after merging, together with the key it was
// filed under and the position of the line that produced it.
type Record struct {
	Key     string
	Raw     []byte
	Time    time.Time
	HasTime bool
	Seq     int
}

// Stats counts what happened while lines were folded in.
type Stats struct {
	Lines    int
	Kept     int
	Replaced int
	Invalid  int
	NoKey    int
}

// ErrNoKey is returned for objects that do not carry a usable merge key.
var ErrNoKey = errors.New("record has no usable key")

// Merger keeps the newest record per key. Records with a parseable timestamp
// win on time; otherwise the later line wins, so shards should be fed in
// oldest-first order.
type Merger struct {
	keyField  string
	timeField string
	seq       int
	order     []string
	byKey     map[string]*Record
	Stats     Stats
}

func NewMerger(keyField, timeField string) *Merger {
	return &Merger{
		keyField:  keyField,
		timeField: timeField,
		byKey:     make(map[string]*Record),
	}
}

// AddLine folds a single JSONL line into the merger. Invalid lines and lines
// without a key are counted and reported to the caller but do not abort the
// run.
func (m *Merger) AddLine(line []byte) error {
	trimmed := bytes.TrimSpace(line)
	if len(trimmed) == 0 {
		return nil
	}
	m.Stats.Lines++
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		m.Stats.Invalid++
		return fmt.Errorf("invalid json: %w", err)
	}
	rawKey, ok := lookupPath(obj, m.keyField)
	if !ok {
		m.Stats.NoKey++
		return ErrNoKey
	}
	var key string
	if err := json.Unmarshal(rawKey, &key); err != nil || key == "" {
		m.Stats.NoKey++
		return ErrNoKey
	}
	m.seq++
	rec := &Record{Key: key, Raw: append([]byte(nil), trimmed...), Seq: m.seq}
	if m.timeField != "" {
		if rawTime, ok := lookupPath(obj, m.timeField); ok {
			var stamp string
			if json.Unmarshal(rawTime, &stamp) == nil {
				if t, err := time.Parse(time.RFC3339, stamp); err == nil {
					rec.Time, rec.HasTime = t, true
				}
			}
		}
	}
	prev, seen := m.byKey[key]
	switch {
	case !seen:
		m.byKey[key] = rec
		m.order = append(m.order, key)
		m.Stats.Kept++
	case newer(rec, prev):
		m.byKey[key] = rec
		m.Stats.Replaced++
	}
	return nil
}

func newer(next, prev *Record) bool {
	if next.HasTime && prev.HasTime && !next.Time.Equal(prev.Time) {
		return next.Time.After(prev.Time)
	}
	return next.Seq > prev.Seq
}

// Records returns the surviving records in first-seen order, or sorted by key
// when sorted is true.
func (m *Merger) Records(sorted bool) []Record {
	out := make([]Record, 0, len(m.order))
	if !sorted {
		for _, key := range m.order {
			out = append(out, *m.byKey[key])
		}
		return out
	}
	keys := append([]string(nil), m.order...)
	sort.Strings(keys)
	for _, key := range keys {
		out = append(out, *m.byKey[key])
	}
	return out
}

// WriteTo streams the merged records as JSONL.
func (m *Merger) WriteTo(w io.Writer, sorted bool) error {
	bw := bufio.NewWriter(w)
	for _, rec := range m.Records(sorted) {
		if _, err := bw.Write(rec.Raw); err != nil {
			return err
		}
		if err := bw.WriteByte('\n'); err != nil {
			return err
		}
	}
	return bw.Flush()
}

// lookupPath resolves a dotted field path such as "meta.updated_at".
func lookupPath(obj map[string]json.RawMessage, path string) (json.RawMessage, bool) {
	if path == "" {
		return nil, false
	}
	cur := obj
	var raw json.RawMessage
	for i, part := range strings.Split(path, ".") {
		if i > 0 {
			if err := json.Unmarshal(raw, &cur); err != nil {
				return nil, false
			}
		}
		next, ok := cur[part]
		if !ok {
			return nil, false
		}
		raw = next
	}
	return raw, true
}
