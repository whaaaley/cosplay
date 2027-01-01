package contract

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"unicode/utf8"
)

// node is a piece of JSON that keeps the order of its keys and those that stand there twice, which a Go map can't.
type node struct {
	// value is a string, a json.Number, a bool, nil, or a json.Delim for an object or a list.
	value   any
	members []member
	// at and end say how far into the file the value begins and ends. Both are the same for what holds no members.
	at, end int64
}

// member is one entry of an object, or one item of a list without a key.
type member struct {
	key string
	// named says how far into the file the key stands.
	named int64
	node
}

func (n node) isObject() bool { return n.value == json.Delim('{') }

func (n node) isList() bool { return n.value == json.Delim('[') }

// text gives the string a node holds, or an empty one.
func (n node) text() string {
	text, _ := n.value.(string)
	return text
}

// find gives the first entry with this key.
func (n node) find(key string) (node, bool) {
	for _, one := range n.members {
		if one.key == key {
			return one.node, true
		}
	}
	return node{}, false
}

// parse gives the JSON in text, or where it breaks as line and column.
func parse(text []byte) (node, string) {
	var whole json.RawMessage
	if err := json.Unmarshal(text, &whole); err != nil {
		return node{}, placeOf(text, err)
	}
	reader := json.NewDecoder(bytes.NewReader(text))
	reader.UseNumber()
	read, err := next(reader)
	if err != nil {
		return node{}, placeOf(text, err)
	}
	return read, ""
}

func next(reader *json.Decoder) (node, error) {
	token, err := reader.Token()
	if err != nil {
		return node{}, fmt.Errorf("read a value: %w", err)
	}
	read := node{value: token, at: reader.InputOffset(), end: reader.InputOffset()}
	if !read.isObject() && !read.isList() {
		return read, nil
	}
	for reader.More() {
		var one member
		if read.isObject() {
			key, err := reader.Token()
			if err != nil {
				return node{}, fmt.Errorf("read a key: %w", err)
			}
			one.key, _ = key.(string)
			one.named = reader.InputOffset()
		}
		if one.node, err = next(reader); err != nil {
			return node{}, err
		}
		read.members = append(read.members, one)
	}
	if _, err := reader.Token(); err != nil {
		return node{}, fmt.Errorf("read the end: %w", err)
	}
	read.end = reader.InputOffset()
	return read, nil
}

func placeOf(text []byte, err error) string {
	at := len(text)
	var broken *json.SyntaxError
	if errors.As(err, &broken) && broken.Error() != "unexpected end of JSON input" {
		at = max(int(broken.Offset)-1, 0)
	}
	before := text[:min(at, len(text))]
	line := bytes.Count(before, []byte("\n")) + 1
	column := utf8.RuneCount(before[bytes.LastIndexByte(before, '\n')+1:]) + 1
	return strconv.Itoa(line) + ":" + strconv.Itoa(column)
}
