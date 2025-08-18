package bencode

import (
	"bytes"
	"errors"
	"fmt"
	"sort"
	"strconv"
)

// Marshal encodes a Go value into bencoded data.
func Marshal(v interface{}) ([]byte, error) {
	var buf bytes.Buffer
	if err := encode(&buf, v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// encode writes the bencoded representation of v to the buffer.
func encode(buf *bytes.Buffer, v interface{}) error {
	switch val := v.(type) {
	case string:
		return encodeString(buf, val)
	case int, int8, int16, int32, int64:
		return encodeInt(buf, v)
	case []interface{}:
		return encodeList(buf, val)
	case map[string]interface{}:
		return encodeDict(buf, val)
	default:
		return errors.New("bencode: unsupported type")
	}
}

// encodeString encodes a string.
func encodeString(buf *bytes.Buffer, s string) error {
	buf.WriteString(strconv.Itoa(len(s)))
	buf.WriteByte(':')
	buf.WriteString(s)
	return nil
}

// encodeInt encodes an integer.
func encodeInt(buf *bytes.Buffer, v interface{}) error {
	// Convert any integer type to int64 for consistent handling.
	i, _ := strconv.ParseInt(fmt.Sprintf("%d", v), 10, 64)
	buf.WriteByte('i')
	buf.WriteString(strconv.FormatInt(i, 10))
	buf.WriteByte('e')
	return nil
}

// encodeList encodes a list.
func encodeList(buf *bytes.Buffer, l []interface{}) error {
	buf.WriteByte('l')
	for _, item := range l {
		if err := encode(buf, item); err != nil {
			return err
		}
	}
	buf.WriteByte('e')
	return nil
}

// encodeDict encodes a dictionary.
func encodeDict(buf *bytes.Buffer, d map[string]interface{}) error {
	buf.WriteByte('d')

	// Keys must be sorted alphabetically.
	keys := make([]string, 0, len(d))
	for k := range d {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		// Encode the key.
		if err := encodeString(buf, k); err != nil {
			return err
		}
		// Encode the value.
		if err := encode(buf, d[k]); err != nil {
			return err
		}
	}

	buf.WriteByte('e')
	return nil
}
