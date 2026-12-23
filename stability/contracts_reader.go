package stability

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

const inheritValue = "inherit"

var (
	upperRegex        = regexp.MustCompile(`([a-z])([A-Z])`)
	protocolNameRegex = regexp.MustCompile(`^\S+/[1-9]\d*$`)
	envNameRegex      = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

var jsonSource = contractSource{noun: "contract", fieldName: snakeCase}

// snakeCase returns a contract field as JSON spells it: remove_after.
func snakeCase(name string) string {
	return strings.ToLower(upperRegex.ReplaceAllString(name, "${1}_${2}"))
}

// contractsReader reads and checks a contracts file.
type contractsReader struct {
	dir      dt.DirPath
	file     *ContractsFile
	problems []Problem
	missing  []missingEntry
	root     jsonNode
	// The files that contracts name, by the contract's name.
	schemas   map[string]jsonNode
	described map[string]jsonNode
}

// missingEntry is something a schema or description defines that has no
// contract: a member of an entry, or a whole command.
type missingEntry struct {
	entry   Entry
	members []string // For a command, all of them.
}

func newContractsReader(dir dt.DirPath) *contractsReader {
	return &contractsReader{
		dir:       dir,
		file:      &ContractsFile{Path: ContractsPath, Entries: []Entry{}},
		schemas:   map[string]jsonNode{},
		described: map[string]jsonNode{},
	}
}

func (r *contractsReader) read(data []byte) {
	var root jsonNode
	var line int
	var err error

	root, line, err = parseJSON(data)
	if err != nil {
		r.add(MalformedFile, line, "", "the file is not valid JSON")
		goto end
	}
	if root.kind != jsonObject {
		r.add(MalformedFile, root.line, "", "the file must hold a JSON object")
		goto end
	}
	r.root = root
	r.readRoot(root)
	r.checkProtocols()
	r.checkCommands()
end:
	return
}

func (r *contractsReader) readRoot(root jsonNode) {
	var found, hasContracts bool

	r.checkRepeats(root, "")
	for _, m := range root.members {
		switch m.name {
		case "spec_version":
			found = true
			r.readSpecVersion(m.value)
		case "contracts":
			hasContracts = true
			r.readEntries(m.value)
		default:
			r.add(UnknownField, m.line, "", "unknown field "+m.name)
		}
	}
	if !found {
		r.add(MissingSpecVersion, root.line, "", `the file needs "spec_version": `+quote(string(newestSpec())))
	}
	if !hasContracts {
		r.add(MissingField, root.line, "", "contracts is required")
	}
}

func (r *contractsReader) readSpecVersion(node jsonNode) {
	version := SpecVersion(node.text)
	message := version.problem()
	if message != "" {
		r.add(BadSpecVersion, node.line, "", message)
		goto end
	}
	r.file.SpecVersion = version
end:
	return
}

func (r *contractsReader) readEntries(list jsonNode) {
	if list.kind != jsonArray {
		r.add(MalformedFile, list.line, "", "contracts must be a list")
		goto end
	}
	for _, node := range list.items {
		if node.kind != jsonObject {
			r.add(MalformedFile, node.line, "", "each contract must be an object")
			continue
		}
		r.readEntry(node)
	}
end:
	return
}

func (r *contractsReader) readEntry(node jsonNode) {
	var entry Entry
	var members jsonNode
	var hasMembers bool
	var b block

	entry = Entry{Line: node.line, Kind: ContractKind(node.textOf("kind")), Name: node.textOf("name")}
	if !r.checkIdentity(node, entry) {
		goto end
	}
	r.checkRepeats(node, entry.String())
	b.line = node.line
	for _, m := range node.members {
		switch m.name {
		case "kind", "name":
			// Read already.
		case "members":
			members = m.value
			hasMembers = true
		default:
			if !r.readOption(&entry, m) {
				r.appendField(&b, m, entry.String())
			}
		}
	}
	entry.Contract = r.contract(b, entry.String())
	r.file.Entries = append(r.file.Entries, entry)
	if hasMembers && !entry.Kind.hasMembers() {
		r.add(FieldNotAllowed, members.line, entry.String(), string(entry.Kind)+" contracts can't have members")
		goto end
	}
	r.readMembers(entry, members)
	if entry.Kind == FormatContract {
		r.checkFormat(entry, members)
	}
end:
	return
}

// checkIdentity reports whether the entry has a usable kind and name.
func (r *contractsReader) checkIdentity(node jsonNode, entry Entry) (ok bool) {
	switch {
	case entry.Kind == "":
		r.add(MissingField, node.line, "", "kind is required")
		goto end
	case !slices.Contains(ContractKinds(), entry.Kind):
		r.add(UnknownKind, node.line, "", "unknown kind "+quote(string(entry.Kind))+"; use one of "+kindNames())
		goto end
	case entry.Name == "":
		r.add(MissingField, node.line, "", "name is required")
		goto end
	case entry.Kind == ProtocolContract && !protocolNameRegex.MatchString(entry.Name):
		r.add(BadValue, node.line, entry.String(), "a protocol's name must end in its version, such as example/1")
	case entry.Kind == EnvContract && !envNameRegex.MatchString(entry.Name):
		r.add(BadValue, node.line, entry.String(), "an environment variable's name can hold only letters, digits and _")
	}
	for _, other := range r.file.Entries {
		if other.Kind == entry.Kind && other.Name == entry.Name && other.Member == "" {
			r.add(DuplicateName, node.line, entry.String(), "there is already a contract for this")
			goto end
		}
	}
	ok = true
end:
	return ok
}

func kindNames() string {
	var names []string

	for _, kind := range ContractKinds() {
		names = append(names, string(kind))
	}
	return strings.Join(names, ", ")
}

// readOption reads a member that only one kind of contract has, and reports
// whether m is one.
func (r *contractsReader) readOption(entry *Entry, m jsonMember) (read bool) {
	var kind ContractKind

	kind = FormatContract
	read = true
	switch m.name {
	case "schema":
		entry.Schema = dt.RelFilepath(m.value.text)
	case "direction":
		entry.Direction = Direction(m.value.text)
		r.checkDirection(*entry, m)
	case "protocols":
		entry.Protocols = r.protocols(*entry, m.value)
	case "description":
		kind = CommandContract
		entry.Description = dt.RelFilepath(m.value.text)
	default:
		read = false
		goto end
	}
	if entry.Kind != kind {
		r.add(FieldNotAllowed, m.line, entry.String(), m.name+" is only for "+string(kind)+" contracts")
	}
end:
	return read
}

func (r *contractsReader) checkDirection(entry Entry, m jsonMember) {
	if !slices.Contains([]Direction{Written, Read, Both}, entry.Direction) {
		r.add(BadValue, m.line, entry.String(), "direction must be written, read or both")
	}
}

func (r *contractsReader) protocols(entry Entry, list jsonNode) (names []string) {
	if list.kind != jsonArray {
		r.add(MalformedFile, list.line, entry.String(), "protocols must be a list of names")
		goto end
	}
	for _, item := range list.items {
		names = append(names, item.text)
	}
end:
	return names
}

// appendField adds a contract field to the block, under the name a Contract:
// block in Go gives it.
func (r *contractsReader) appendField(b *block, m jsonMember, owner string) {
	var name string

	for _, field := range Fields() {
		if snakeCase(field) == m.name {
			name = field
		}
	}
	if name == "" {
		r.add(UnknownField, m.line, owner, "unknown field "+m.name)
		goto end
	}
	for _, f := range b.fields {
		if f.name == name {
			// checkRepeats reported it.
			goto end
		}
	}
	if m.value.kind != jsonString || m.value.text == "" {
		r.add(MalformedFile, m.line, owner, m.name+" must be text")
		m.value.text = ""
	}
	b.fields = append(b.fields, blockField{name: name, value: m.value.text, line: m.line})
end:
	return
}

func (r *contractsReader) contract(b block, owner string) (c *Contract) {
	var problems []Problem

	c, problems = readContract(b, jsonSource)
	for _, problem := range problems {
		r.add(problem.Kind, problem.Line, owner, problem.Message)
	}
	return c
}

func (r *contractsReader) readMembers(parent Entry, node jsonNode) {
	var members []jsonMember

	if node.line == 0 {
		// The contract has no members.
		goto end
	}
	if node.kind != jsonObject {
		r.add(MalformedFile, node.line, parent.String(), "members must be an object")
		goto end
	}
	r.checkRepeats(node, parent.String())
	members = slices.Clone(node.members)
	if parent.Kind == FormatContract {
		// A field's parent must be read before it.
		slices.SortStableFunc(members, func(a, b jsonMember) int {
			return strings.Count(a.name, "/") - strings.Count(b.name, "/")
		})
	}
	for _, m := range members {
		r.readMember(parent, m)
	}
end:
	return
}

func (r *contractsReader) readMember(owner Entry, m jsonMember) {
	var b block

	parent := r.parentOf(owner, m.name)
	entry := Entry{Kind: owner.Kind, Name: owner.Name, Member: m.name, Line: m.line}
	switch {
	case m.value.kind == jsonString && m.value.text == inheritValue:
		entry.Inherited = true
		entry.Contract = parent.Contract
	case m.value.kind == jsonObject:
		r.checkRepeats(m.value, entry.String())
		b.line = m.line
		for _, field := range m.value.members {
			r.appendField(&b, field, entry.String())
		}
		entry.Contract = r.contract(b, entry.String())
	default:
		r.add(MalformedFile, m.line, entry.String(), `write "inherit" or a contract`)
	}
	r.checkLevel(entry, parent)
	r.file.Entries = append(r.file.Entries, entry)
}

// parentOf returns the entry a member inherits from: for a field inside
// another field, the nearest one that has a contract.
func (r *contractsReader) parentOf(owner Entry, name string) (parent Entry) {
	parent = owner
	if owner.Kind != FormatContract {
		goto end
	}
	for _, entry := range r.file.Entries {
		if entry.Kind == owner.Kind && entry.Name == owner.Name && entry.Member != "" &&
			strings.HasPrefix(name, entry.Member+"/") && len(entry.Member) > len(parent.Member) {
			parent = entry
		}
	}
end:
	return parent
}

func (r *contractsReader) checkLevel(entry, parent Entry) {
	if entry.Contract == nil || parent.Contract == nil || !entry.Contract.Stability.promisesMore(parent.Contract.Stability) {
		goto end
	}
	r.problems = append(r.problems, moreStable(Problem{File: ContractsPath, Line: entry.Line, Symbol: entry.String()},
		entry.Contract.Stability, parent.String(), parent.Contract.Stability))
end:
	return
}

// checkFormat compares a format's members with the fields of its schema.
func (r *contractsReader) checkFormat(entry Entry, members jsonNode) {
	var fields []string
	var ok bool

	if entry.Direction == "" {
		r.add(MissingField, entry.Line, entry.String(), "direction is required for a format")
	}
	if entry.Schema == "" {
		r.add(MissingField, entry.Line, entry.String(), "schema is required for a format")
		goto end
	}
	fields, ok = r.schemaFields(entry)
	if !ok {
		goto end
	}
	for _, field := range fields {
		_, ok = members.member(field)
		if !ok {
			r.add(MissingContract, entry.Line, entry.String()+" "+field, `needs its own contract or "inherit" in members, because `+string(entry.Schema)+" defines it")
			r.missing = append(r.missing, missingEntry{entry: Entry{Kind: entry.Kind, Name: entry.Name, Member: field}})
		}
	}
	for _, m := range members.members {
		if !slices.Contains(fields, m.name) {
			r.add(UnknownMember, m.line, entry.String()+" "+m.name, string(entry.Schema)+" has no such field; write its path, such as /site or /pages/*/title")
		}
	}
end:
	return
}

// schemaFields reads the format's schema file and returns its fields.
func (r *contractsReader) schemaFields(entry Entry) (fields []string, ok bool) {
	var data []byte
	var root jsonNode
	var unread []string
	var err error

	if !filepath.IsLocal(filepath.FromSlash(string(entry.Schema))) {
		r.add(BadSchema, entry.Line, entry.String(), "schema must be a path inside the module")
		goto end
	}
	data, err = dt.FilepathJoin(r.dir, entry.Schema).ReadFile()
	if err != nil {
		r.add(BadSchema, entry.Line, entry.String(), "cannot read "+string(entry.Schema))
		goto end
	}
	root, _, err = parseJSON(data)
	if err != nil || root.kind != jsonObject {
		r.add(BadSchema, entry.Line, entry.String(), string(entry.Schema)+" is not a JSON object")
		goto end
	}
	r.schemas[entry.Name] = root
	fields, unread = schemaFields(root)
	for _, ref := range unread {
		r.add(BadSchema, entry.Line, entry.String(), string(entry.Schema)+" has a $ref that can't be followed: "+ref+"; a reference must point inside the same file")
	}
	ok = true
end:
	return fields, ok
}

// checkProtocols reports formats that name a protocol with no contract.
func (r *contractsReader) checkProtocols() {
	var names []string

	for _, entry := range r.file.Entries {
		if entry.Kind == ProtocolContract {
			names = append(names, entry.Name)
		}
	}
	for _, entry := range r.file.Entries {
		for _, name := range entry.Protocols {
			if !slices.Contains(names, name) {
				r.add(UnknownProtocol, entry.Line, entry.String(), "protocol "+quote(name)+" has no contract in this file")
			}
		}
	}
}

// checkRepeats reports a name used twice in one object, where JSON would
// silently keep only one.
func (r *contractsReader) checkRepeats(node jsonNode, owner string) {
	seen := map[string]bool{}
	for _, m := range node.members {
		if seen[m.name] {
			r.add(DuplicateField, m.line, owner, m.name+" is given twice")
		}
		seen[m.name] = true
	}
}

func (r *contractsReader) add(kind ProblemKind, line int, owner, message string) {
	r.problems = append(r.problems, Problem{Kind: kind, File: ContractsPath, Line: line, Symbol: owner, Message: message})
}
