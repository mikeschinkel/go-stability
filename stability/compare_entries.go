package stability

import (
	"slices"
	"strings"
)

// entryComparer compares the contracts files of two versions of a module.
type entryComparer struct {
	before, after *Index
	changes       []Change
}

func compareEntries(before, after *Index) []Change {
	c := entryComparer{before: before, after: after}
	for _, old := range before.entries() {
		c.compareEntry(old)
	}
	for _, current := range after.entries() {
		c.findAdded(current)
	}
	return c.changes
}

func (x *Index) entries() (entries []Entry) {
	if x.Contracts != nil {
		entries = x.Contracts.Entries
	}
	return entries
}

// entry returns the entry for the same thing as other. A text is the same one
// whichever group it is in.
func (x *Index) entry(other Entry) (entry Entry, found bool) {
	for _, candidate := range x.entries() {
		if candidate.Kind == other.Kind && candidate.Member == other.Member &&
			(candidate.Name == other.Name || (other.Kind == TextContract && other.Member != "")) {
			entry = candidate
			found = true
			goto end
		}
	}
end:
	return entry, found
}

func (c *entryComparer) compareEntry(old Entry) {
	var change Change

	current, kept := c.after.entry(old)
	parent, parentKept := c.after.entry(Entry{Kind: old.Kind, Name: old.Name})
	isMember := old.Member != ""
	if old.Kind == TextContract && !isMember {
		// The name only groups texts.
		goto end
	}
	if kept {
		if !isMember || !old.Inherited || !current.Inherited || old.Kind == TextContract {
			c.changes = append(c.changes, relabeled(entryChange(old, current))...)
		}
		c.compareContents(old, current)
		goto end
	}
	if isMember && old.Kind != TextContract && (!parentKept || c.fieldGone(old)) {
		// It went with the thing it is part of.
		goto end
	}
	change = entryChange(old, old)
	change.Kind = Removed
	change.Line = parent.Line
	change.Message = "removed"
	change.new = nil
	switch {
	case c.after.stillThere(old):
		c.changes = append(c.changes, relabeled(change)...)
	case old.Kind == TextContract:
		// A text can't be reworded and kept, so new wording is a change.
		change.Kind = Broken
		change.Message = "the text was reworded or removed"
		c.changes = append(c.changes, change)
	case old.Kind == CommandContract && c.renamed(old):
		change.Kind = Extended
		change.Message = "renamed, and the old name still works"
		c.changes = append(c.changes, change)
	default:
		c.changes = append(c.changes, change)
	}
end:
	return
}

// fieldGone reports whether a format's field went with the field it is in.
func (c *entryComparer) fieldGone(old Entry) (gone bool) {
	if old.Kind != FormatContract {
		goto end
	}
	for _, entry := range c.before.entries() {
		if entry.Kind == old.Kind && entry.Name == old.Name && entry.Member != "" && strings.HasPrefix(old.Member, entry.Member+"/") {
			_, kept := c.after.entry(entry)
			gone = gone || !kept
		}
	}
end:
	return gone
}

// stillThere reports whether the source, a schema or a description still has
// what an entry was for, so that only its contract is gone.
func (x *Index) stillThere(entry Entry) (found bool) {
	switch entry.Kind {
	case TextContract, EnvContract:
		value := entry.Member
		if entry.Kind == EnvContract {
			value = entry.Name
		}
		found = slices.ContainsFunc(x.calls, func(call sourceCall) bool {
			return call.kind == entry.Kind && slices.Contains(call.values, value)
		})
	case FormatContract, CommandContract:
		found = slices.ContainsFunc(x.missing, func(missing missingEntry) bool {
			return missing.entry.Kind == entry.Kind && missing.entry.Name == entry.Name &&
				(missing.entry.Member == entry.Member || slices.Contains(missing.members, entry.Member))
		})
	case ProtocolContract:
		// The contract is all there is.
	}
	return found
}

func entryChange(old, current Entry) Change {
	change := Change{
		File: ContractsPath, Line: current.Line, Symbol: current.String(), old: old.Contract, new: current.Contract,
		name: current.Name, isText: current.Kind == TextContract,
	}
	if current.Member != "" {
		change.name = current.Name + " " + current.Member
		change.parent = current.Name
	}
	if change.isText {
		// The group's name means nothing to a reader.
		change.name = current.Member
		change.parent = ""
	}
	return change
}

func (c *entryComparer) findAdded(current Entry) {
	_, found := c.before.entry(current)
	if !found && current.Contract != nil && (current.Kind != TextContract || current.Member != "") {
		change := entryChange(Entry{}, current)
		change.Kind = Added
		change.Message = "added"
		c.changes = append(c.changes, change)
	}
}

// compareContents compares the files that say what a format or a command is.
func (c *entryComparer) compareContents(old, current Entry) {
	if old.Member != "" {
		goto end
	}
	switch old.Kind {
	case FormatContract:
		c.compareFormat(old, current)
	case CommandContract:
		c.compareCommand(old)
	case TextContract, ProtocolContract, EnvContract:
		// The name is all there is.
	}
end:
	return
}

// changed adds a change to one part of the thing the entry is for, or to the
// whole when the part has no contract.
func (c *entryComparer) changed(kind ChangeKind, owner Entry, member, message string) {
	var old, current Entry
	var found bool

	old, found = c.before.entry(Entry{Kind: owner.Kind, Name: owner.Name, Member: member})
	for !found && member != "" {
		// A part of a format's field, such as the items of a list, belongs to
		// the field.
		member = member[:max(0, strings.LastIndexByte(member, '/'))]
		old, found = c.before.entry(Entry{Kind: owner.Kind, Name: owner.Name, Member: member})
	}
	current, found = c.after.entry(old)
	if !found {
		current = Entry{Kind: old.Kind, Name: old.Name, Member: old.Member}
	}
	change := entryChange(old, current)
	change.Kind = kind
	change.Message = message
	c.changes = append(c.changes, change)
}
