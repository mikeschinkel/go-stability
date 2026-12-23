package stability

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

type jsonKind int

const (
	jsonOther jsonKind = iota // A number, true, false or null.
	jsonString
	jsonArray
	jsonObject
)

// jsonNode is a JSON value that remembers its line, so that a problem can
// point at it.
type jsonNode struct {
	kind    jsonKind
	line    int
	text    string // A string's value.
	items   []jsonNode
	members []jsonMember
}

// jsonMember is one name and value of an object, in the order written.
type jsonMember struct {
	name  string
	line  int
	value jsonNode
}

// member returns the value of the object's first member with this name.
func (n jsonNode) member(name string) (value jsonNode, found bool) {
	for _, m := range n.members {
		if m.name == name {
			value = m.value
			found = true
			goto end
		}
	}
end:
	return value, found
}

type jsonParser struct {
	data    []byte
	decoder *json.Decoder
}

// parseJSON returns the one JSON value in data. When there is an error, line
// says where it is.
func parseJSON(data []byte) (node jsonNode, line int, err error) {
	var syntax *json.SyntaxError

	p := jsonParser{data: data, decoder: json.NewDecoder(bytes.NewReader(data))}
	p.decoder.UseNumber()
	node, err = p.value()
	if err != nil {
		goto end
	}
	_, err = p.decoder.Token()
	switch {
	case errors.Is(err, io.EOF):
		err = nil
	case err == nil:
		err = NewErr(ErrInvalidJSON, "reason", "text follows the end of the value")
	}
end:
	line = p.line()
	if errors.As(err, &syntax) {
		line = p.lineAt(syntax.Offset)
	}
	if err != nil {
		err = WithErr(err, ErrInvalidJSON)
	}
	return node, line, err
}

func (p *jsonParser) value() (node jsonNode, err error) {
	var token json.Token

	token, err = p.decoder.Token()
	if err != nil {
		goto end
	}
	node.line = p.line()
	switch t := token.(type) {
	case string:
		node.kind = jsonString
		node.text = t
	case json.Delim:
		if t == '[' {
			node.kind = jsonArray
			node.items, err = p.array()
		} else {
			node.kind = jsonObject
			node.members, err = p.object()
		}
	}
end:
	return node, err
}

func (p *jsonParser) array() (items []jsonNode, err error) {
	var item jsonNode

	for p.decoder.More() {
		item, err = p.value()
		if err != nil {
			goto end
		}
		items = append(items, item)
	}
	_, err = p.decoder.Token()
end:
	return items, err
}

func (p *jsonParser) object() (members []jsonMember, err error) {
	var name jsonNode
	var value jsonNode

	for p.decoder.More() {
		name, err = p.value()
		if err != nil {
			goto end
		}
		value, err = p.value()
		if err != nil {
			goto end
		}
		members = append(members, jsonMember{name: name.text, line: name.line, value: value})
	}
	_, err = p.decoder.Token()
end:
	return members, err
}

// line returns the line the decoder has read up to.
func (p *jsonParser) line() int {
	return p.lineAt(p.decoder.InputOffset())
}

func (p *jsonParser) lineAt(offset int64) int {
	end := min(max(offset, 0), int64(len(p.data)))
	return 1 + bytes.Count(p.data[:end], []byte("\n"))
}
