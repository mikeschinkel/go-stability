package stability

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

// describedCommand is one command in a description file.
type describedCommand struct {
	name    string // With the commands it is under: "tool plugin add".
	parent  string // The name of the command it is under, if any.
	members []string
}

// commandShape is the description of a command.
func commandShape() *jsonShape {
	value := &jsonShape{kind: jsonObject, fields: map[string]*jsonShape{
		"name": stringShape, "type": stringShape, "default": anyShape, "accepted_values": listOf(stringShape),
		"min": numberShape, "max": numberShape, "description": stringShape,
	}}
	argument := &jsonShape{kind: jsonObject, required: []string{"name"}, fields: maps.Clone(value.fields)}
	argument.fields["required"] = boolShape
	flag := &jsonShape{kind: jsonObject, required: []string{"name"}, fields: map[string]*jsonShape{
		"name": stringShape, "aliases": listOf(stringShape), "value": value, "required": boolShape,
		"repeatable": boolShape, "subcommands_inherit": boolShape, "description": stringShape, "hidden": boolShape,
	}}
	exitCode := &jsonShape{kind: jsonObject, required: []string{"code"}, fields: map[string]*jsonShape{
		"code": numberShape, "description": stringShape,
	}}
	rule := &jsonShape{kind: jsonObject, fields: map[string]*jsonShape{
		"conflicts": listOf(stringShape), "flag": stringShape, "requires": listOf(stringShape),
	}}
	command := &jsonShape{kind: jsonObject, required: []string{"name"}}
	command.fields = map[string]*jsonShape{
		"name": stringShape, "aliases": listOf(stringShape), "flags": listOf(flag), "arguments": listOf(argument),
		"commands": listOf(command), "exit_codes": listOf(exitCode), "rules": listOf(rule), "syntax": stringShape,
		"description": stringShape, "hidden": boolShape,
	}
	return command
}

func descriptionShape() *jsonShape {
	conventions := &jsonShape{kind: jsonObject, fields: map[string]*jsonShape{
		"value_separators": listOf(stringShape), "group_flags": boolShape, "flags_first": boolShape,
		"flag_terminator": stringShape,
	}}
	return &jsonShape{kind: jsonObject, required: []string{"command"}, fields: map[string]*jsonShape{
		"spec_version": anyShape, "command": commandShape(), "conventions": conventions,
	}}
}

// descriptionReader reads and checks a description file.
type descriptionReader struct {
	path     dt.RelFilepath
	root     jsonNode
	commands []describedCommand
	problems []Problem
}

func (r *descriptionReader) read(data []byte) {
	var root, version, command jsonNode
	var line int
	var found bool
	var message string
	var err error

	root, line, err = parseJSON(data)
	if err != nil {
		r.add(MalformedFile, line, "", "the file is not valid JSON")
		goto end
	}
	r.problems = descriptionShape().check(root, "the file")
	version, found = root.member("spec_version")
	if root.kind == jsonObject && !found {
		r.add(MissingSpecVersion, root.line, "", `the file needs "spec_version": `+quote(string(newestSpec())))
	}
	if found {
		message = SpecVersion(version.text).problem()
	}
	if message != "" {
		r.add(BadSpecVersion, version.line, "", message)
	}
	if len(r.problems) > 0 {
		// The rest needs a file with the right shape.
		goto end
	}
	r.root = root
	command, _ = root.member("command")
	r.readCommand(command, "", nil)
end:
	for i := range r.problems {
		r.problems[i].File = r.path
	}
}

// readCommand reads a command and those under it. The inherited names are the
// flags it accepts from the commands above it.
func (r *descriptionReader) readCommand(node jsonNode, parent string, inherited []string) {
	command := describedCommand{name: node.textOf("name"), parent: parent}
	if strings.ContainsRune(command.name, ' ') {
		// Contracts name a command with those above it, separated by spaces.
		r.add(BadValue, node.line, "", "the command name "+quote(command.name)+" has a space in it")
	}
	if parent != "" {
		command.name = parent + " " + command.name
	}
	flags, inheritable := r.readFlags(node, command.name)
	command.members = append(command.members, flagNames(node)...)
	command.members = append(command.members, r.readArguments(node, command.name)...)
	command.members = append(command.members, r.readExitCodes(node, command.name)...)
	r.checkSyntax(node, command.name)
	r.checkRules(node, command.name, slices.Concat(flags, inherited))
	r.commands = append(r.commands, command)
	r.checkCommandNames(node, command.name)
	for _, child := range node.itemsOf("commands") {
		r.readCommand(child, command.name, slices.Concat(inheritable, inherited))
	}
}

func flagNames(command jsonNode) (names []string) {
	for _, flag := range command.itemsOf("flags") {
		names = append(names, flag.textOf("name"))
	}
	return names
}

// readFlags returns every name of the command's flags, and those that the
// commands under it accept too.
func (r *descriptionReader) readFlags(command jsonNode, owner string) (names, inheritable []string) {
	var inherit, value jsonNode

	for _, flag := range command.itemsOf("flags") {
		own := allNames(flag)
		names = r.addNames(names, own, flag.line, owner)
		inherit, _ = flag.member("subcommands_inherit")
		if inherit.text == "true" {
			inheritable = append(inheritable, own...)
		}
		value, _ = flag.member("value")
		r.checkCount(value, owner+" "+flag.textOf("name"))
	}
	return names, inheritable
}

func (r *descriptionReader) readArguments(command jsonNode, owner string) (names []string) {
	for _, argument := range command.itemsOf("arguments") {
		names = r.addNames(names, []string{argument.textOf("name")}, argument.line, owner)
		r.checkCount(argument, owner)
	}
	return names
}

// checkCount checks how many values an argument or a flag takes.
func (r *descriptionReader) checkCount(node jsonNode, owner string) {
	var value jsonNode
	var found bool
	var err error

	limits := [2]int{1, 1}
	for i, name := range []string{"min", "max"} {
		value, found = node.member(name)
		if !found {
			// Without max there is no limit to exceed.
			limits[1] = limits[0]
			continue
		}
		limits[i], err = strconv.Atoi(value.text)
		if err != nil || limits[i] < 0 {
			r.add(BadValue, value.line, owner, name+" must be a whole number, 0 or more")
			goto end
		}
	}
	if limits[1] < limits[0] {
		r.add(BadValue, value.line, owner, "max is less than min, which is "+strconv.Itoa(limits[0]))
	}
end:
	return
}

func (r *descriptionReader) readExitCodes(command jsonNode, owner string) (names []string) {
	for _, exit := range command.itemsOf("exit_codes") {
		code, _ := exit.member("code")
		_, err := strconv.Atoi(code.text)
		if err != nil {
			r.add(BadValue, code.line, owner, "code must be a whole number")
			continue
		}
		names = r.addNames(names, []string{"exit " + code.text}, exit.line, owner)
	}
	return names
}

func (r *descriptionReader) checkSyntax(command jsonNode, owner string) {
	syntax, found := command.member("syntax")
	if !found {
		goto end
	}
	for _, name := range []string{"flags", "arguments", "rules"} {
		if len(command.itemsOf(name)) > 0 {
			r.add(FieldNotAllowed, syntax.line, owner, "a command has either syntax or "+name+", not both")
		}
	}
end:
	return
}

// checkRules reports a rule about a flag that the command doesn't accept.
func (r *descriptionReader) checkRules(command jsonNode, owner string, flags []string) {
	for _, rule := range command.itemsOf("rules") {
		_, conflicts := rule.member("conflicts")
		_, requires := rule.member("requires")
		flag := rule.textOf("flag")
		if conflicts == requires || requires != (flag != "") {
			r.add(BadValue, rule.line, owner, "a rule has either conflicts, or flag and requires")
			continue
		}
		named := slices.Concat(rule.textsOf("conflicts"), rule.textsOf("requires"))
		if requires {
			named = append(named, flag)
		}
		for _, name := range named {
			if !slices.Contains(flags, name) {
				r.add(BadValue, rule.line, owner, "a rule names "+name+", which is not a flag of this command")
			}
		}
	}
}

func (r *descriptionReader) checkCommandNames(command jsonNode, owner string) {
	var names []string

	for _, child := range command.itemsOf("commands") {
		names = r.addNames(names, allNames(child), child.line, owner)
	}
}

// addNames adds more to names, and reports any that is there already.
func (r *descriptionReader) addNames(names, more []string, line int, owner string) []string {
	for _, name := range more {
		if slices.Contains(names, name) {
			r.add(DuplicateName, line, owner, name+" is given twice")
			continue
		}
		names = append(names, name)
	}
	return names
}

// allNames returns the name and aliases of a flag or command.
func allNames(node jsonNode) []string {
	return append([]string{node.textOf("name")}, node.textsOf("aliases")...)
}

func (r *descriptionReader) add(kind ProblemKind, line int, owner, message string) {
	if owner != "" {
		owner = string(CommandContract) + " " + owner
	}
	r.problems = append(r.problems, Problem{Kind: kind, Line: line, Symbol: owner, Message: message})
}
