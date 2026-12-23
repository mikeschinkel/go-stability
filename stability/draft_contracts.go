package stability

import (
	"bytes"
	"encoding/json"
	"path"
	"slices"
	"strings"
)

// contractsDrafter adds contracts to a contracts file.
type contractsDrafter struct {
	entries []jsonNode
	since   Release
	added   int
}

// draftContracts returns the contracts file with what it lacks added.
func (x *Index) draftContracts(args DraftArgs) (file DraftFile, err error) {
	var root jsonNode

	d := contractsDrafter{since: args.Since}
	root = x.root
	if x.Contracts == nil {
		root = jsonNode{kind: jsonObject, members: []jsonMember{
			{name: "spec_version", value: textNode(string(newestSpec()))},
			{name: "contracts", value: jsonNode{kind: jsonArray}},
		}}
	}
	d.entries = slices.Clone(root.itemsOf("contracts"))
	for _, missing := range x.missing {
		d.addMissing(missing)
	}
	for _, call := range x.calls {
		for _, value := range call.values {
			if slices.Contains(args.Cover, call.kind) && !x.hasContract(call.kind, value) {
				d.addCall(x.textGroup(call), call.kind, value)
			}
		}
	}
	file = DraftFile{Path: ContractsPath, Contracts: d.added}
	if d.added == 0 {
		goto end
	}
	root.members = slices.Clone(root.members)
	for i := range root.members {
		if root.members[i].name == "contracts" {
			root.members[i].value.items = d.entries
		}
	}
	file.Content, err = root.encode()
end:
	return file, err
}

// textGroup names the text contract that a call's text belongs to: the
// directory of its package.
func (x *Index) textGroup(call sourceCall) (name string) {
	name = path.Dir(string(call.file))
	if name == "." {
		name = path.Base(x.Module)
	}
	return name
}

func (d *contractsDrafter) addCall(group string, kind ContractKind, value string) {
	if kind == EnvContract {
		d.entry(Entry{Kind: kind, Name: value})
		return
	}
	d.addMember(d.entry(Entry{Kind: kind, Name: group}), value)
}

func (d *contractsDrafter) addMissing(missing missingEntry) {
	i := d.entry(missing.entry)
	if missing.entry.Member != "" {
		d.addMember(i, missing.entry.Member)
	}
	for _, member := range missing.members {
		d.addMember(i, member)
	}
}

// entry returns the place of the contract for this kind and name, after adding
// it if there is none.
func (d *contractsDrafter) entry(entry Entry) (i int) {
	var node jsonNode

	i = d.find(entry.Kind, entry.Name)
	if i >= 0 {
		goto end
	}
	node.kind = jsonObject
	node.members = []jsonMember{{name: "kind", value: textNode(string(entry.Kind))}, {name: "name", value: textNode(entry.Name)}}
	if entry.Description != "" {
		node.members = append(node.members, jsonMember{name: "description", value: textNode(string(entry.Description))})
	}
	node.members = append(node.members,
		jsonMember{name: snakeCase(StabilityField), value: textNode(string(d.level(entry)))},
		jsonMember{name: snakeCase(SinceField), value: textNode(d.since.String())})
	i = len(d.entries)
	d.entries = append(d.entries, node)
	d.added++
end:
	return i
}

func (d *contractsDrafter) find(kind ContractKind, name string) int {
	return slices.IndexFunc(d.entries, func(node jsonNode) bool {
		return node.textOf("kind") == string(kind) && node.textOf("name") == name
	})
}

// level is experimental, unless the command is under one that is internal.
func (d *contractsDrafter) level(entry Entry) (level Level) {
	var i int

	level = Experimental
	if entry.Kind != CommandContract {
		goto end
	}
	i = d.find(entry.Kind, entry.Name[:max(0, strings.LastIndexByte(entry.Name, ' '))])
	if i >= 0 && d.entries[i].textOf(snakeCase(StabilityField)) == string(Internal) {
		level = Internal
	}
end:
	return level
}

// addMember adds a member that inherits, unless it is there already.
func (d *contractsDrafter) addMember(i int, name string) {
	inherited := jsonMember{name: name, value: textNode(inheritValue)}
	members, found := d.entries[i].member("members")
	_, exists := members.member(name)
	if exists {
		return
	}
	d.added++
	members.kind = jsonObject
	members.members = append(slices.Clone(members.members), inherited)
	d.entries[i].members = slices.Clone(d.entries[i].members)
	if !found {
		d.entries[i].members = append(d.entries[i].members, jsonMember{name: "members", value: members})
		return
	}
	for j := range d.entries[i].members {
		if d.entries[i].members[j].name == "members" {
			d.entries[i].members[j].value = members
		}
	}
}

func textNode(text string) jsonNode {
	return jsonNode{kind: jsonString, text: text}
}

// encode returns the value as indented JSON, with names in their order.
func (n jsonNode) encode() (text []byte, err error) {
	var compact, indented bytes.Buffer

	err = n.write(&compact)
	if err != nil {
		goto end
	}
	err = json.Indent(&indented, compact.Bytes(), "", "  ")
	if err != nil {
		goto end
	}
	indented.WriteByte('\n')
	text = indented.Bytes()
end:
	return text, err
}

func (n jsonNode) write(w *bytes.Buffer) (err error) {
	switch n.kind {
	case jsonNull:
		w.WriteString("null")
	case jsonBool, jsonNumber:
		w.WriteString(n.text)
	case jsonString:
		err = writeText(w, n.text)
	case jsonArray:
		err = n.writeArray(w)
	case jsonObject:
		err = n.writeObject(w)
	}
	return err
}

func (n jsonNode) writeArray(w *bytes.Buffer) (err error) {
	w.WriteByte('[')
	for i, item := range n.items {
		if i > 0 {
			w.WriteByte(',')
		}
		err = item.write(w)
		if err != nil {
			goto end
		}
	}
	w.WriteByte(']')
end:
	return err
}

func (n jsonNode) writeObject(w *bytes.Buffer) (err error) {
	w.WriteByte('{')
	for i, m := range n.members {
		if i > 0 {
			w.WriteByte(',')
		}
		err = writeText(w, m.name)
		if err != nil {
			goto end
		}
		w.WriteByte(':')
		err = m.value.write(w)
		if err != nil {
			goto end
		}
	}
	w.WriteByte('}')
end:
	return err
}

// writeText writes a JSON string, leaving <, > and & readable.
func writeText(w *bytes.Buffer, text string) (err error) {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	err = enc.Encode(text)
	return err
}
