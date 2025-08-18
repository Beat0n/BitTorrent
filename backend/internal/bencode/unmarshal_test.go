package bencode

import (
	"reflect"
	"testing"
)

func TestUnmarshal(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		want    interface{}
		wantErr bool
	}{
		// String tests
		{
			name: "simple string",
			data: "4:spam",
			want: "spam",
		},
		{
			name: "empty string",
			data: "0:",
			want: "",
		},
		{
			name:    "string with invalid length",
			data:    "5:spam",
			wantErr: true,
		},
		{
			name:    "string with missing colon",
			data:    "4spam",
			wantErr: true,
		},

		// Integer tests
		{
			name: "positive integer",
			data: "i42e",
			want: int64(42),
		},
		{
			name: "negative integer",
			data: "i-42e",
			want: int64(-42),
		},
		{
			name: "zero",
			data: "i0e",
			want: int64(0),
		},
		{
			name:    "integer with no end 'e'",
			data:    "i42",
			wantErr: true,
		},
		{
			name:    "integer with invalid characters",
			data:    "i42xe",
			wantErr: true,
		},

		// List tests
		{
			name: "simple list",
			data: "l4:spami42ee",
			want: []interface{}{"spam", int64(42)},
		},
		{
			name: "nested list",
			data: "l4:spaml1:ai1eee",
			want: []interface{}{"spam", []interface{}{"a", int64(1)}},
		},
		{
			name: "empty list",
			data: "le",
			want: []interface{}{},
		},
		{
			name:    "list with no end 'e'",
			data:    "l4:spam",
			wantErr: true,
		},

		// Dictionary tests
		{
			name: "simple dictionary",
			data: "d3:cow3:moo4:spam4:eggse",
			want: map[string]interface{}{"cow": "moo", "spam": "eggs"},
		},
		{
			name: "dictionary with mixed value types",
			data: "d4:spaml1:ai1eee",
			want: map[string]interface{}{"spam": []interface{}{"a", int64(1)}},
		},
		{
			name: "empty dictionary",
			data: "de",
			want: map[string]interface{}{},
		},
		{
			name:    "dictionary with no end 'e'",
			data:    "d3:cow3:moo",
			wantErr: true,
		},
		{
			name:    "dictionary with non-string key",
			data:    "di1e3:mooe",
			wantErr: true,
		},

		// Complex nested test
		{
			name: "complex nested structure",
			data: "d4:infod5:filesld6:lengthi1024e4:pathl4:dir18:file.txteee4:name3:pieee",
			want: map[string]interface{}{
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
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Unmarshal([]byte(tt.data))
			if tt.wantErr {
				if err == nil {
					t.Errorf("Unmarshal() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Errorf("Unmarshal() unexpected error = %v", err)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Unmarshal() got = %#v, want %#v", got, tt.want)
			}
		})
	}
}
