package stability

import (
	"maps"
	"slices"
	"strings"
)

// valueSet is what a schema allows in one place. Nil means anything.
type valueSet struct {
	types  []string
	values []string // The allowed values, when the schema lists them.
}

// readValues returns what the schema node allows.
func (r *schemaReader) readValues(node jsonNode, refs []string) (set valueSet) {
	for _, m := range node.members {
		switch m.name {
		case "type":
			set.types = commonNames(set.types, typeNames(m.value))
		case "properties":
			// A schema that lists fields and no type means an object.
			set.types = commonNames(set.types, []string{"object"})
		case "enum":
			set.values = commonNames(set.values, encodeAll(m.value.items))
		case "const":
			set.values = commonNames(set.values, encodeAll([]jsonNode{m.value}))
		case "$ref":
			target, found := r.resolve(m.value.text)
			if found && !slices.Contains(refs, m.value.text) {
				set = set.common(r.readValues(target, append(slices.Clone(refs), m.value.text)))
			}
		case "allOf":
			for _, item := range m.value.items {
				set = set.common(r.readValues(item, refs))
			}
		case "anyOf", "oneOf":
			set = set.common(r.readAny(m.value.items, refs))
		}
	}
	return set
}

// readAny returns what at least one of the schema nodes allows.
func (r *schemaReader) readAny(nodes []jsonNode, refs []string) (set valueSet) {
	for i, node := range nodes {
		other := r.readValues(node, refs)
		if i == 0 {
			set = other
			continue
		}
		set.types = eitherNames(set.types, other.types)
		set.values = eitherNames(set.values, other.values)
	}
	return set
}

func (s valueSet) common(other valueSet) valueSet {
	return valueSet{types: commonNames(s.types, other.types), values: commonNames(s.values, other.values)}
}

// commonNames returns the names in both lists, where nil is every name.
func commonNames(a, b []string) (names []string) {
	switch {
	case a == nil:
		names = b
	case b == nil:
		names = a
	default:
		names = []string{}
		for _, name := range a {
			if slices.Contains(b, name) {
				names = append(names, name)
			}
		}
	}
	return names
}

// eitherNames returns the names in one list or the other, where nil is every
// name.
func eitherNames(a, b []string) (names []string) {
	if a != nil && b != nil {
		names = append(slices.Clone(a), b...)
	}
	return names
}

// typeNames returns the types a schema's type allows. Every integer is a
// number too.
func typeNames(node jsonNode) (names []string) {
	names = []string{}
	if node.kind == jsonString {
		names = append(names, node.text)
	}
	for _, item := range node.items {
		names = append(names, item.text)
	}
	if slices.Contains(names, "number") && !slices.Contains(names, "integer") {
		names = append(names, "integer")
	}
	return names
}

func encodeAll(nodes []jsonNode) (values []string) {
	values = []string{}
	for _, node := range nodes {
		text, err := node.encode()
		if err == nil {
			values = append(values, strings.TrimSpace(string(text)))
		}
	}
	return values
}

// readRequired returns the fields an object must have to match the node.
func (r *schemaReader) readRequired(node jsonNode, refs []string) (names []string) {
	for _, m := range node.members {
		switch m.name {
		case "required":
			names = append(names, node.textsOf("required")...)
		case "$ref":
			target, found := r.resolve(m.value.text)
			if found && !slices.Contains(refs, m.value.text) {
				names = append(names, r.readRequired(target, append(slices.Clone(refs), m.value.text))...)
			}
		case "allOf":
			for _, item := range m.value.items {
				names = append(names, r.readRequired(item, refs)...)
			}
		case "anyOf", "oneOf":
			names = append(names, r.requiredByAll(m.value.items, refs)...)
		}
	}
	return names
}

func (r *schemaReader) requiredByAll(nodes []jsonNode, refs []string) (names []string) {
	for i, node := range nodes {
		other := r.readRequired(node, refs)
		if i == 0 {
			names = other
			continue
		}
		names = slices.DeleteFunc(names, func(name string) bool { return !slices.Contains(other, name) })
	}
	return names
}

// formatPlace is one place in a format: the whole of it, a field, or the items
// of a list.
type formatPlace struct {
	valueSet
	required bool
}

// schemaPlaces returns every place the schema describes by its path.
func schemaPlaces(root jsonNode) map[string]formatPlace {
	r := schemaReader{root: root, places: map[string][]jsonNode{"": {root}}}
	r.read(root, "", []string{"#"})
	places := map[string]formatPlace{}
	for path, nodes := range r.places {
		place := formatPlace{valueSet: r.readAny(nodes, nil)}
		slash := strings.LastIndexByte(path, '/')
		if slash >= 0 {
			place.required = slices.Contains(r.requiredByAll(r.places[path[:slash]], nil), unescapePointer(path[slash+1:]))
		}
		places[path] = place
	}
	return places
}

// compareFormat compares what two versions of a format allow. A change is
// judged by who is on the other side: readers of what the module writes, and
// writers of what it reads.
func (c *entryComparer) compareFormat(old, current Entry) {
	var before, after map[string]formatPlace
	var beforeRoot, afterRoot jsonNode
	var beforeFound, afterFound bool

	start := len(c.changes)
	written := old.Direction != Read
	read := old.Direction != Written
	if current.Direction != old.Direction && current.Direction != Both {
		c.changed(Broken, old, "", "direction changed from "+string(old.Direction)+" to "+string(current.Direction))
	}
	for _, protocol := range old.Protocols {
		if !slices.Contains(current.Protocols, protocol) {
			c.changed(Broken, old, "", "no longer part of protocol "+protocol)
		}
	}
	beforeRoot, beforeFound = c.before.schemas[old.Name]
	afterRoot, afterFound = c.after.schemas[old.Name]
	if !beforeFound || !afterFound {
		// lint reports a schema that can't be read.
		goto end
	}
	before = schemaPlaces(beforeRoot)
	after = schemaPlaces(afterRoot)
	for _, path := range slices.Sorted(maps.Keys(before)) {
		place, kept := after[path]
		if kept {
			c.comparePlace(old, path, before[path], place, written, read)
		}
	}
	for _, path := range slices.Sorted(maps.Keys(after)) {
		_, found := before[path]
		parent := path[:max(0, strings.LastIndexByte(path, '/'))]
		_, parentFound := before[parent]
		if !found && parentFound && after[path].required && read {
			c.changed(Broken, old, parent, "requires a new field, "+path)
		}
	}
end:
	c.markProtocol(start, current)
}

func (c *entryComparer) comparePlace(owner Entry, path string, before, after formatPlace, written, read bool) {
	where := ""
	if strings.HasSuffix(path, "*") {
		where = path + ": "
	}
	lost, gained := compareNames(before.types, after.types)
	switch {
	case (lost && read) || (gained && written):
		c.changed(Broken, owner, path, where+"type changed from "+nameList(before.types)+" to "+nameList(after.types))
	case lost || gained:
		c.changed(Extended, owner, path, where+"type changed from "+nameList(before.types)+" to "+nameList(after.types))
	}
	lost, gained = compareNames(before.values, after.values)
	switch {
	case (lost && read) || (gained && written):
		c.changed(Broken, owner, path, where+"allowed values changed from "+nameList(before.values)+" to "+nameList(after.values))
	case lost || gained:
		c.changed(Extended, owner, path, where+"allowed values changed from "+nameList(before.values)+" to "+nameList(after.values))
	}
	switch {
	case before.required && !after.required && written:
		c.changed(Broken, owner, path, "is no longer always written")
	case !before.required && after.required && read:
		c.changed(Broken, owner, path, "is required now")
	case before.required != after.required:
		c.changed(Extended, owner, path, "whether it is required changed")
	}
}

// compareNames reports whether any name was lost and whether any was gained,
// where nil is every name.
func compareNames(before, after []string) (lost, gained bool) {
	without := func(names, other []string) bool {
		if other == nil {
			return false
		}
		return names == nil || slices.ContainsFunc(names, func(name string) bool { return !slices.Contains(other, name) })
	}
	return without(before, after), without(after, before)
}

func nameList(names []string) (list string) {
	list = "anything"
	if names != nil {
		sorted := slices.Sorted(slices.Values(names))
		if slices.Contains(sorted, "number") {
			sorted = slices.DeleteFunc(sorted, func(name string) bool { return name == "integer" })
		}
		list = strings.Join(slices.Compact(sorted), " or ")
	}
	return list
}

// markProtocol notes the protocol whose promise the format's breaking changes
// break, if it is still in one.
func (c *entryComparer) markProtocol(start int, current Entry) {
	for _, name := range current.Protocols {
		protocol, found := c.before.entry(Entry{Kind: ProtocolContract, Name: name})
		if !found || !protocol.Contract.promised().binding() {
			continue
		}
		for i := start; i < len(c.changes); i++ {
			if c.changes[i].Kind == Broken {
				c.changes[i].protocol = name
			}
		}
	}
}
