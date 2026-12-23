package stability

import (
	"slices"
	"strings"
)

// jsonShape says what a JSON value must look like.
type jsonShape struct {
	kind     jsonKind
	any      bool       // Every value is allowed.
	items    *jsonShape // What an array holds.
	fields   map[string]*jsonShape
	required []string
}

var (
	anyShape    = &jsonShape{any: true}
	boolShape   = &jsonShape{kind: jsonBool}
	numberShape = &jsonShape{kind: jsonNumber}
	stringShape = &jsonShape{kind: jsonString}
)

func listOf(items *jsonShape) *jsonShape {
	return &jsonShape{kind: jsonArray, items: items}
}

// check returns every way node differs from the shape. The name is the field
// that holds it.
func (s *jsonShape) check(node jsonNode, name string) (problems []Problem) {
	if s.any {
		goto end
	}
	if node.kind != s.kind {
		problems = append(problems, Problem{Kind: MalformedFile, Line: node.line, Message: name + " must be " + s.kind.describe()})
		goto end
	}
	for _, item := range node.items {
		problems = append(problems, s.items.check(item, "each item of "+name)...)
	}
	if s.kind == jsonObject {
		problems = append(problems, s.checkFields(node)...)
	}
end:
	return problems
}

func (s *jsonShape) checkFields(node jsonNode) (problems []Problem) {
	var seen []string

	for _, m := range node.members {
		field, known := s.fields[m.name]
		switch {
		case slices.Contains(seen, m.name):
			problems = append(problems, Problem{Kind: DuplicateField, Line: m.line, Message: m.name + " is given twice"})
		case !known:
			problems = append(problems, Problem{Kind: UnknownField, Line: m.line, Message: "unknown field " + m.name})
		default:
			problems = append(problems, field.check(m.value, m.name)...)
		}
		seen = append(seen, m.name)
	}
	for _, name := range s.required {
		if !slices.Contains(seen, name) {
			problems = append(problems, Problem{Kind: MissingField, Line: node.line, Message: name + " is required"})
		}
	}
	return problems
}

func (k jsonKind) describe() string {
	return strings.Split("null,true or false,a number,text,a list,an object", ",")[k]
}
