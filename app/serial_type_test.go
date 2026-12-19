package main

import "testing"

func TestSerialTypeSize(t *testing.T) {
	tests := []struct {
		name       string
		serialType uint64
		wantSize   int
		wantErr    bool
	}{
		{name: "null", serialType: 0, wantSize: 0},
		{name: "int8", serialType: 1, wantSize: 1},
		{name: "int16", serialType: 2, wantSize: 2},
		{name: "int24", serialType: 3, wantSize: 3},
		{name: "int32", serialType: 4, wantSize: 4},
		{name: "int48", serialType: 5, wantSize: 6},
		{name: "int64", serialType: 6, wantSize: 8},
		{name: "float64", serialType: 7, wantSize: 8},
		{name: "const zero", serialType: 8, wantSize: 0},
		{name: "const one", serialType: 9, wantSize: 0},
		{name: "reserved 10", serialType: 10, wantErr: true},
		{name: "reserved 11", serialType: 11, wantErr: true},
		{name: "empty blob", serialType: 12, wantSize: 0},
		{name: "empty text", serialType: 13, wantSize: 0},
		{name: "blob 4 bytes", serialType: 20, wantSize: 4},
		{name: "text 5 bytes (table)", serialType: 23, wantSize: 5},
		{name: "text 7 bytes (oranges)", serialType: 27, wantSize: 7},
		{name: "text 93 bytes (sample.db)", serialType: 199, wantSize: 93},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotSize, err := serialTypeSize(tc.serialType)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("serialTypeSize(%d) = (%d, nil), want error", tc.serialType, gotSize)
				}
				return
			}
			if err != nil {
				t.Fatalf("serialTypeSize(%d) unexpected error: %v", tc.serialType, err)
			}
			if gotSize != tc.wantSize {
				t.Fatalf("serialTypeSize(%d) = %d, want %d", tc.serialType, gotSize, tc.wantSize)
			}
		})
	}
}
