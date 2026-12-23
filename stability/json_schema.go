package stability

import (
	"slices"
	"strings"
)

// schemaReader lists the fields a JSON Schema defines.
type schemaReader struct {
	root   jsonNode
	fields []string
	// unread is every reference that could not be followed.
	unread []string
	// places holds the parts of the schema that describe each path. It is nil
	// when only the fields are needed.
	places map[string][]jsonNode
}

// schemaFields returns the path of each field in the schema as a JSON Pointer,
// with "*" for any item of an array and any key of a map: "/pages/*/title".
func schemaFields(root jsonNode) (fields, unread []string) {
	r := schemaReader{root: root}
	r.read(root, "", []string{"#"})
	return r.fields, r.unread
}

// read adds the fields node defines under path. refs holds the references
// being followed, so that a schema that contains itself is read once.
func (r *schemaReader) read(node jsonNode, path string, refs []string) {
	for _, m := range node.members {
		switch m.name {
		case "$ref":
			r.readRef(m.value.text, path, refs)
		case "properties":
			r.readProperties(m.value, path, refs)
		case "items", "additionalProperties":
			r.readPlace(m.value, path+"/*", refs)
		case "prefixItems":
			for _, item := range m.value.items {
				r.readPlace(item, path+"/*", refs)
			}
		case "patternProperties":
			for _, pattern := range m.value.members {
				r.readPlace(pattern.value, path+"/*", refs)
			}
		case "allOf", "anyOf", "oneOf":
			r.readEach(m.value, path, refs)
		case "if", "then", "else":
			r.read(m.value, path, refs)
		}
	}
}

// readPlace reads the schema of a field, or of a list's items.
func (r *schemaReader) readPlace(node jsonNode, path string, refs []string) {
	if r.places != nil && node.kind == jsonObject {
		r.places[path] = append(r.places[path], node)
	}
	r.read(node, path, refs)
}

func (r *schemaReader) readEach(list jsonNode, path string, refs []string) {
	for _, item := range list.items {
		r.read(item, path, refs)
	}
}

func (r *schemaReader) readProperties(node jsonNode, path string, refs []string) {
	var field string

	for _, m := range node.members {
		field = path + "/" + escapePointer(m.name)
		if !slices.Contains(r.fields, field) {
			r.fields = append(r.fields, field)
		}
		r.readPlace(m.value, field, refs)
	}
}

func (r *schemaReader) readRef(ref, path string, refs []string) {
	var target jsonNode
	var found bool

	if slices.Contains(refs, ref) {
		goto end
	}
	target, found = r.resolve(ref)
	if !found {
		if !slices.Contains(r.unread, ref) {
			r.unread = append(r.unread, ref)
		}
		goto end
	}
	r.read(target, path, append(slices.Clone(refs), ref))
end:
	return
}

// resolve returns the part of this schema that ref points at.
func (r *schemaReader) resolve(ref string) (node jsonNode, found bool) {
	var pointer string

	pointer, found = strings.CutPrefix(ref, "#")
	if !found || (pointer != "" && !strings.HasPrefix(pointer, "/")) {
		found = false
		goto end
	}
	node = r.root
	if pointer == "" {
		goto end
	}
	for _, name := range strings.Split(pointer[1:], "/") {
		node, found = node.member(unescapePointer(name))
		if !found {
			goto end
		}
	}
end:
	return node, found
}

func escapePointer(name string) string {
	return strings.NewReplacer("~", "~0", "/", "~1").Replace(name)
}

func unescapePointer(name string) string {
	return strings.NewReplacer("~1", "/", "~0", "~").Replace(name)
}
