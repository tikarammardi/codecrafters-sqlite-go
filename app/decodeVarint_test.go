package main

import (
	"bytes"
	"testing"
)

func TestDecodeVarint(t *testing.T) {
	tests := []struct {
		name      string
		input     []byte
		wantVal   uint64
		wantBytes int
	}{
		{
			name:      "single byte zero",
			input:     []byte{0x00},
			wantVal:   0,
			wantBytes: 1,
		},
		{
			name:      "single byte max payload",
			input:     []byte{0x7f},
			wantVal:   127,
			wantBytes: 1,
		},
		{
			name:      "two byte varint from sample.db (199)",
			input:     []byte{0x81, 0x47},
			wantVal:   199,
			wantBytes: 2,
		},
		{
			name:      "two byte varint from sample.db (185)",
			input:     []byte{0x81, 0x39},
			wantVal:   185,
			wantBytes: 2,
		},
		{
			name:      "trailing bytes do not affect decoding",
			input:     []byte{0x81, 0x47, 0x74, 0x61},
			wantVal:   199,
			wantBytes: 2,
		},
		{
			name:      "nine byte varint uses full 8 bits on 9th byte",
			input:     []byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0xff},
			wantVal:   0xff,
			wantBytes: 9,
		},
		{
			name:      "empty slice",
			input:     []byte{},
			wantVal:   0,
			wantBytes: 0,
		},
		{
			name:      "truncated continuation varint",
			input:     []byte{0x81},
			wantVal:   0,
			wantBytes: 0, // adjust if you decide to return partial value/count on truncation
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotVal, gotBytes := decodeVarint(tc.input)
			if gotVal != tc.wantVal || gotBytes != tc.wantBytes {
				t.Fatalf(
					"decodeVarint(%x) = (%d, %d), want (%d, %d)",
					tc.input, gotVal, gotBytes, tc.wantVal, tc.wantBytes,
				)
			}
		})
	}
}

func TestDecodeVarint_MaxUint64NineBytes(t *testing.T) {
	// 8 continuation bytes with 0x7f payload + 0xff on byte 9 = math.MaxUint64
	input := bytes.Repeat([]byte{0xff}, 9)
	gotVal, gotBytes := decodeVarint(input)
	if gotBytes != 9 {
		t.Fatalf("bytesRead = %d, want 9", gotBytes)
	}
	if gotVal != ^uint64(0) {
		t.Fatalf("value = %#x, want %#x", gotVal, ^uint64(0))
	}
}
