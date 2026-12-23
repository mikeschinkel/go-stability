package stability

import (
	"slices"
	"strconv"
	"strings"
)

// commandNode finds a command in the module's description files, along with
// the commands above it, nearest first.
func (x *Index) commandNode(name string) (node jsonNode, above []jsonNode, found bool) {
	words := strings.Split(name, " ")
	node, found = x.described[words[0]]
	if !found {
		goto end
	}
	node, found = node.member("command")
	for _, word := range words[1:] {
		above = append([]jsonNode{node}, above...)
		node, found = named(node.itemsOf("commands"), word)
		if !found {
			goto end
		}
	}
end:
	return node, above, found
}

// named returns the flag or command that has a name or alias.
func named(nodes []jsonNode, name string) (node jsonNode, found bool) {
	for _, candidate := range nodes {
		if slices.Contains(allNames(candidate), name) {
			node = candidate
			found = true
			goto end
		}
	}
end:
	return node, found
}

// renamed reports whether a command, or a part of one, has another name now
// and still works under the old one.
func (c *entryComparer) renamed(old Entry) (found bool) {
	node, above, commandFound := c.after.commandNode(old.Name)
	if !commandFound || old.Member == "" {
		found = commandFound
		goto end
	}
	_, found = findFlag(node, above, old.Member)
	if !found {
		found = c.argumentRenamed(old, node)
	}
end:
	return found
}

// findFlag returns a flag that the command accepts, its own or one it
// inherits.
func findFlag(command jsonNode, above []jsonNode, name string) (flag jsonNode, found bool) {
	flag, found = named(command.itemsOf("flags"), name)
	for _, parent := range above {
		if found {
			goto end
		}
		flag, found = named(parent.itemsOf("flags"), name)
		found = found && flag.isTrue("subcommands_inherit")
	}
end:
	return flag, found
}

// argumentRenamed reports whether a new argument took the place of an old one.
// Nobody writes an argument's name on a command line.
func (c *entryComparer) argumentRenamed(old Entry, node jsonNode) (renamed bool) {
	before, _, _ := c.before.commandNode(old.Name)
	arguments := node.itemsOf("arguments")
	place := slices.Index(namesOf(before.itemsOf("arguments")), old.Member)
	if place >= 0 && place < len(arguments) {
		renamed = !slices.Contains(namesOf(before.itemsOf("arguments")), arguments[place].textOf("name"))
	}
	return renamed
}

func namesOf(nodes []jsonNode) (names []string) {
	for _, node := range nodes {
		names = append(names, node.textOf("name"))
	}
	return names
}

func (n jsonNode) isTrue(name string) bool {
	value, _ := n.member(name)
	return value.text == "true"
}

func (n jsonNode) numberOf(name string, missing int) (number int) {
	value, found := n.member(name)
	number = missing
	if found {
		// lint reports a value that isn't a whole number.
		number, _ = strconv.Atoi(value.text)
	}
	return number
}

// compareCommand finds command lines that worked and no longer do, or mean
// something else now.
func (c *entryComparer) compareCommand(owner Entry) {
	before, _, beforeFound := c.before.commandNode(owner.Name)
	after, above, afterFound := c.after.commandNode(owner.Name)
	if !beforeFound || !afterFound {
		// lint reports a description that can't be read.
		goto end
	}
	for _, alias := range before.textsOf("aliases") {
		if !slices.Contains(allNames(after), alias) {
			c.changed(Broken, owner, "", "alias "+alias+" was removed")
		}
	}
	if before.textOf("syntax") != after.textOf("syntax") {
		c.changed(Broken, owner, "", "syntax changed from "+quote(before.textOf("syntax"))+" to "+quote(after.textOf("syntax")))
	}
	c.compareFlags(owner, before, after, above)
	c.compareArguments(owner, before.itemsOf("arguments"), after.itemsOf("arguments"))
	c.compareRules(owner, before, after)
	if !strings.Contains(owner.Name, " ") {
		c.compareConventions(owner)
	}
end:
	return
}

func (c *entryComparer) compareFlags(owner Entry, before, after jsonNode, above []jsonNode) {
	for _, old := range before.itemsOf("flags") {
		name := old.textOf("name")
		current, kept := findFlag(after, above, name)
		if !kept {
			// Its own entry says that it was removed.
			continue
		}
		for _, alias := range old.textsOf("aliases") {
			if !slices.Contains(allNames(current), alias) {
				c.changed(Broken, owner, name, "alias "+alias+" was removed")
			}
		}
		if !old.isTrue("required") && current.isTrue("required") {
			c.changed(Broken, owner, name, "is required now")
		}
		if old.isTrue("repeatable") && !current.isTrue("repeatable") {
			c.changed(Broken, owner, name, "can no longer be repeated")
		}
		if old.isTrue("subcommands_inherit") && !current.isTrue("subcommands_inherit") {
			c.changed(Broken, owner, name, "is no longer accepted by subcommands")
		}
		c.compareFlagValue(owner, name, old, current)
	}
	for _, flag := range after.itemsOf("flags") {
		_, found := named(before.itemsOf("flags"), flag.textOf("name"))
		if !found && flag.isTrue("required") && !slices.ContainsFunc(flag.textsOf("aliases"), func(alias string) bool {
			_, found := named(before.itemsOf("flags"), alias)
			return found
		}) {
			c.changed(Broken, owner, "", "requires a new flag, "+flag.textOf("name"))
		}
	}
}

func (c *entryComparer) compareFlagValue(owner Entry, name string, old, current jsonNode) {
	before, had := old.member("value")
	after, has := current.member("value")
	switch {
	case had && !has:
		c.changed(Broken, owner, name, "no longer takes a value")
	case !had && has && after.numberOf("min", 1) > 0:
		c.changed(Broken, owner, name, "takes a value now")
	case had && has:
		c.compareValue(owner, name, before, after)
	}
}

// compareValue compares what a flag or an argument accepts.
func (c *entryComparer) compareValue(owner Entry, name string, before, after jsonNode) {
	var lost, gained bool

	if before.textOf("type") != after.textOf("type") {
		c.changed(Broken, owner, name, "type changed from "+quote(before.textOf("type"))+" to "+quote(after.textOf("type")))
	}
	beforeDefault, _ := before.member("default")
	afterDefault, _ := after.member("default")
	texts := encodeAll([]jsonNode{beforeDefault, afterDefault})
	if texts[0] != texts[1] {
		c.changed(Broken, owner, name, "default changed from "+texts[0]+" to "+texts[1])
	}
	beforeValues, afterValues := before.listOf("accepted_values"), after.listOf("accepted_values")
	lost, gained = compareNames(beforeValues, afterValues)
	switch {
	case lost:
		c.changed(Broken, owner, name, "accepted values changed from "+nameList(beforeValues)+" to "+nameList(afterValues))
	case gained:
		c.changed(Extended, owner, name, "accepted values changed from "+nameList(beforeValues)+" to "+nameList(afterValues))
	}
	beforeMin, beforeMax := before.countLimits()
	afterMin, afterMax := after.countLimits()
	if afterMin > beforeMin {
		c.changed(Broken, owner, name, "takes at least "+strconv.Itoa(afterMin)+" values now, not "+strconv.Itoa(beforeMin))
	}
	if afterMax >= 0 && (beforeMax < 0 || afterMax < beforeMax) {
		c.changed(Broken, owner, name, "takes at most "+strconv.Itoa(afterMax)+" now, and took "+limitName(beforeMax))
	}
}

func limitName(limit int) (name string) {
	name = "any number"
	if limit >= 0 {
		name = strconv.Itoa(limit)
	}
	return name
}

// listOf returns the strings of an array member, or nil when it is absent.
func (n jsonNode) listOf(name string) (texts []string) {
	_, found := n.member(name)
	if found {
		texts = append([]string{}, n.textsOf(name)...)
	}
	return texts
}

// countLimits returns how many values an argument or a flag takes. A negative
// maximum is no limit.
func (n jsonNode) countLimits() (minimum, maximum int) {
	_, hasMin := n.member("min")
	minimum = n.numberOf("min", 1)
	maximum = 1
	if hasMin {
		maximum = -1
	}
	maximum = n.numberOf("max", maximum)
	return minimum, maximum
}

func (c *entryComparer) compareArguments(owner Entry, before, after []jsonNode) {
	for i, old := range before {
		name := old.textOf("name")
		place := slices.Index(namesOf(after), name)
		switch {
		case place < 0 && i < len(after) && !slices.Contains(namesOf(before), after[i].textOf("name")):
			// Another name for the same argument.
			place = i
		case place < 0:
			// Its own entry says that it was removed.
			continue
		case place != i:
			c.changed(Broken, owner, name, "moved from place "+strconv.Itoa(i+1)+" to "+strconv.Itoa(place+1))
		}
		if !old.isTrue("required") && after[place].isTrue("required") {
			c.changed(Broken, owner, name, "is required now")
		}
		c.compareValue(owner, name, old, after[place])
	}
	for i, argument := range after {
		if i >= len(before) && argument.isTrue("required") && !slices.Contains(namesOf(before), argument.textOf("name")) {
			c.changed(Broken, owner, "", "requires a new argument, "+argument.textOf("name"))
		}
	}
}

// compareRules finds new rules that a command line which worked could break.
func (c *entryComparer) compareRules(owner Entry, before, after jsonNode) {
	var old []string

	for _, rule := range before.itemsOf("rules") {
		old = append(old, ruleText(rule))
	}
	known := func(flag string) bool {
		_, found := named(before.itemsOf("flags"), flag)
		_, isNew := named(after.itemsOf("flags"), flag)
		// A flag from a command above was accepted already.
		return found || !isNew
	}
	for _, rule := range after.itemsOf("rules") {
		needed := rule.textsOf("conflicts")
		if rule.textOf("flag") != "" {
			needed = append(needed, rule.textOf("flag"))
		}
		text := ruleText(rule)
		if !slices.Contains(old, text) && !slices.ContainsFunc(needed, func(flag string) bool { return !known(flag) }) {
			c.changed(Broken, owner, "", "has a new rule: "+text)
		}
	}
}

func ruleText(rule jsonNode) (text string) {
	conflicts := rule.textsOf("conflicts")
	requires := rule.textsOf("requires")
	slices.Sort(conflicts)
	slices.Sort(requires)
	text = strings.Join(conflicts, " conflicts with ")
	if len(requires) > 0 {
		text = rule.textOf("flag") + " requires " + strings.Join(requires, " and ")
	}
	return text
}

func (c *entryComparer) compareConventions(owner Entry) {
	before, _ := c.before.described[owner.Name].member("conventions")
	after, _ := c.after.described[owner.Name].member("conventions")
	for _, separator := range before.textsOf("value_separators") {
		if !slices.Contains(after.textsOf("value_separators"), separator) {
			c.changed(Broken, owner, "", "value separator "+quote(separator)+" was removed")
		}
	}
	if before.isTrue("group_flags") && !after.isTrue("group_flags") {
		c.changed(Broken, owner, "", "flags can no longer be grouped")
	}
	if !before.isTrue("flags_first") && after.isTrue("flags_first") {
		c.changed(Broken, owner, "", "flags must come first now")
	}
	if before.textOf("flag_terminator") != "" && before.textOf("flag_terminator") != after.textOf("flag_terminator") {
		c.changed(Broken, owner, "", "flag terminator "+quote(before.textOf("flag_terminator"))+" was removed")
	}
}
