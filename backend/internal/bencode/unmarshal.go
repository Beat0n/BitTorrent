package bencode

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strconv"
)

// Unmarshal decodes bencoded data and returns the corresponding Go value.
func Unmarshal(data []byte) (interface{}, error) {
	reader := bufio.NewReader(bytes.NewReader(data))
	return decode(reader)
}

// decode reads from the reader and decodes the next bencoded value.
func decode(reader *bufio.Reader) (interface{}, error) {
	// Peek at the first byte to determine the type
	b, err := reader.Peek(1)
	if err != nil {
		return nil, err
	}

	switch {
	case b[0] >= '0' && b[0] <= '9':
		return decodeString(reader)
	case b[0] == 'i':
		return decodeInt(reader)
	case b[0] == 'l':
		return decodeList(reader)
	case b[0] == 'd':
		return decodeDict(reader)
	default:
		return nil, errors.New("bencode: invalid type character")
	}
}

// decodeString decodes a bencoded string.
// Format: <length>:<content>
func decodeString(reader *bufio.Reader) (string, error) {
	// Read until the colon to get the length
	lenStr, err := reader.ReadString(':')
	if err != nil {
		return "", err
	}

	// Remove the colon and parse the length
	length, err := strconv.ParseInt(lenStr[:len(lenStr)-1], 10, 64)
	if err != nil {
		return "", err
	}

	// Read the string content
	buf := make([]byte, length)
	if _, err := io.ReadFull(reader, buf); err != nil {
		return "", err
	}

	return string(buf), nil
}

// decodeInt decodes a bencoded integer.
// Format: i<number>e
func decodeInt(reader *bufio.Reader) (int64, error) {
	// Discard the 'i'
	if _, err := reader.Discard(1); err != nil {
		return 0, err
	}

	// Read until the 'e' to get the number
	numStr, err := reader.ReadString('e')
	if err != nil {
		return 0, err
	}

	// Remove the 'e' and parse the integer
	num, err := strconv.ParseInt(numStr[:len(numStr)-1], 10, 64)
	if err != nil {
		return 0, err
	}

	return num, nil
}

// decodeList decodes a bencoded list.
// Format: l<elements>e
func decodeList(reader *bufio.Reader) ([]interface{}, error) {
	// Discard the 'l'
	if _, err := reader.Discard(1); err != nil {
		return nil, err
	}

	list := []interface{}{}
	for {
		// Peek at the next character
		b, err := reader.Peek(1)
		if err != nil {
			return nil, err
		}

		// If 'e', end of list
		if b[0] == 'e' {
			break
		}

		// Decode the next element
		elem, err := decode(reader)
		if err != nil {
			return nil, err
		}
		list = append(list, elem)
	}

	// Discard the 'e'
	if _, err := reader.Discard(1); err != nil {
		return nil, err
	}
	return list, nil
}

// decodeDict decodes a bencoded dictionary.
// Format: d<key-value pairs>e
func decodeDict(reader *bufio.Reader) (map[string]interface{}, error) {
	// Discard the 'd'
	if _, err := reader.Discard(1); err != nil {
		return nil, err
	}

	dict := make(map[string]interface{})
	for {
		// Peek at the next character
		b, err := reader.Peek(1)
		if err != nil {
			return nil, err
		}

		// If 'e', end of dictionary
		if b[0] == 'e' {
			break
		}

		// Decode the key (must be a string)
		key, err := decodeString(reader)
		if err != nil {
			return nil, err
		}

		// Decode the value
		value, err := decode(reader)
		if err != nil {
			return nil, err
		}

		dict[key] = value
	}

	// Discard the 'e'
	if _, err := reader.Discard(1); err != nil {
		return nil, err
	}
	return dict, nil
}

