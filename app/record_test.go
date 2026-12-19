package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestDecodeRecord_SqliteSchemaOranges(t *testing.T) {
	// Record header + body from the oranges cell (excluding payload size 0x78 and rowid 0x03).
	record := []byte{
		0x07, 0x17, 0x1b, 0x1b, 0x01, 0x81, 0x47,
		't', 'a', 'b', 'l', 'e',
		'o', 'r', 'a', 'n', 'g', 'e', 's',
		'o', 'r', 'a', 'n', 'g', 'e', 's',
		0x01,
	}
	sqlText := "CREATE TABLE oranges\n(\n\tid integer primary key autoincrement,\n\tname text,\n\tdescription text\n)"
	record = append(record, []byte(sqlText)...)

	cols, err := decodeRecord(record)
	if err != nil {
		t.Fatalf("decodeRecord unexpected error: %v", err)
	}
	if len(cols) != 5 {
		t.Fatalf("got %d columns, want 5", len(cols))
	}

	if got := string(cols[0]); got != "table" {
		t.Fatalf("col[0] (type) = %q, want %q", got, "table")
	}
	if got := string(cols[1]); got != "oranges" {
		t.Fatalf("col[1] (name) = %q, want %q", got, "oranges")
	}
	if got := string(cols[2]); got != "oranges" {
		t.Fatalf("col[2] (tbl_name) = %q, want %q", got, "oranges")
	}
	if !bytes.Equal(cols[3], []byte{0x01}) {
		t.Fatalf("col[3] (rootpage) = %x, want 01", cols[3])
	}
	if got := string(cols[4]); !strings.HasPrefix(got, "CREATE TABLE oranges") || len(got) != 93 {
		t.Fatalf("col[4] (sql) len=%d prefix=%q, want len=93 starting with CREATE TABLE oranges", len(got), got[:min(20, len(got))])
	}
}

func TestDecodeRecord_TruncatedHeader(t *testing.T) {
	if _, err := decodeRecord([]byte{0x07, 0x17}); err == nil {
		t.Fatal("expected error for truncated record header, got nil")
	}
}
