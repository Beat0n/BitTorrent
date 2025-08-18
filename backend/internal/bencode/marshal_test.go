package bencode

import (
	"bytes"
	"testing"
)

func TestMarshal(t *testing.T) {
	tests := []struct {
		name    string
		data    interface{}
		want    string
		wantErr bool
	}{
		// String tests
		{
			name: "simple string",
			data: "spam",
			want: "4:spam",
		},
		{
			name: "empty string",
			data: "",
			want: "0:",
		},

		// Integer tests
		{
			name: "positive integer",
			data: int64(42),
			want: "i42e",
		},
		{
			name: "negative integer",
			data: -42, // Default int type
			want: "i-42e",
		},
		{
			name: "zero",
			data: 0,
			want: "i0e",
		},

		// List tests
		{
			name: "simple list",
			data: []interface{}{"spam", int64(42)},
			want: "l4:spami42ee",
		},
		{
			name: "nested list",
			data: []interface{}{"spam", []interface{}{"a", int64(1)}},
			want: "l4:spaml1:ai1eee",
		},
		{
			name: "empty list",
			data: []interface{}{},
			want: "le",
		},

		// Dictionary tests
		{
			name: "simple dictionary",
			data: map[string]interface{}{"cow": "moo", "spam": "eggs"},
			// Keys must be sorted: "cow", "spam"
			want: "d3:cow3:moo4:spam4:eggse",
		},
		{
			name: "dictionary with mixed value types",
			data: map[string]interface{}{"spam": []interface{}{"a", int64(1)}},
			want: "d4:spaml1:ai1eee",
		},
		{
			name: "empty dictionary",
			data: map[string]interface{}{},
			want: "de",
		},
		{
			name: "unsorted keys dictionary",
			data: map[string]interface{}{"z": "last", "a": "first"},
			want: "d1:a5:first1:z4:laste",
		},

		// Complex nested test from Unmarshal
		{
			name: "complex nested structure",
			data: map[string]interface{}{
				"info": map[string]interface{}{
					"files": []interface{}{
						map[string]interface{}{
							"length": int64(1024),
							"path":   []interface{}{"dir1", "file.txt"},
						},
					},
					"name": "pie",
				},
			},
			// Note: keys inside "info" dict must be sorted: "files", "name"
			// Keys inside "files" list item must be sorted: "length", "path"
			want: "d4:infod5:filesld6:lengthi1024e4:pathl4:dir18:file.txteee4:name3:pieee",
		},

		// Unsupported type
		{
			name:    "unsupported type",
			data:    float64(1.23),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Marshal(tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("Marshal() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !bytes.Equal(got, []byte(tt.want)) {
				t.Errorf("Marshal() got = %s, want %s", string(got), tt.want)
			}
		})
	}
}
