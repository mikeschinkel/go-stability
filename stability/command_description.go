package stability

import (
	"slices"
	"strconv"

	"github.com/mikeschinkel/go-dt"
)

// describedCommand is one command in a description file.
type describedCommand struct {
	name    string // With the commands it is under: "tool plugin add".
	parent  string // The name of the command it is under, if any.
	members []string
}

// commandShape is the description of a command. It uses OpenCLI's names, and
// takes the fields OpenCLI has that say nothing about which command lines are
// valid, so that an OpenCLI file needs only a spec_version to be used here.
func commandShape() *jsonShape {
	arity := &jsonShape{kind: jsonObject, fields: map[string]*jsonShape{"minimum": numberShape, "maximum": numberShape}}
	argument := &jsonShape{kind: jsonObject, required: []string{"name"}, fields: map[string]*jsonShape{
		"name": stringShape, "required": boolShape, "arity": arity, "acceptedValues": listOf(stringShape),
		"type": stringShape, "default": anyShape,
		"group": stringShape, "description": stringShape, "hidden": boolShape, "metadata": anyShape,
	}}
	option := &jsonShape{kind: jsonObject, required: []string{"name"}, fields: map[string]*jsonShape{
		"name": stringShape, "aliases": listOf(stringShape), "required": boolShape, "arguments": listOf(argument),
		"recursive": boolShape, "repeatable": boolShape,
		"group": stringShape, "description": stringShape, "hidden": boolShape, "metadata": anyShape,
	}}
	exitCode := &jsonShape{kind: jsonObject, required: []string{"code"}, fields: map[string]*jsonShape{
		"code": numberShape, "description": stringShape,
	}}
	rule := &jsonShape{kind: jsonObject, fields: map[string]*jsonShape{
		"conflicts": listOf(stringShape), "option": stringShape, "requires": listOf(stringShape),
	}}
	command := &jsonShape{kind: jsonObject, required: []string{"name"}}
	command.fields = map[string]*jsonShape{
		"name": stringShape, "aliases": listOf(stringShape), "options": listOf(option), "arguments": listOf(argument),
		"commands": listOf(command), "exitCodes": listOf(exitCode), "rules": listOf(rule), "syntax": stringShape,
		"description": stringShape, "hidden": boolShape, "examples": listOf(stringShape), "interactive": boolShape,
		"metadata": anyShape,
	}
	return command
}

func descriptionShape() *jsonShape {
	// OpenCLI's draft says optionArgumentSeparator where its schema and
	// examples say optionSeparator.
	conventions := &jsonShape{kind: jsonObject, fields: map[string]*jsonShape{
		"groupOptions": boolShape, "optionArgumentSeparator": stringShape, "optionSeparator": stringShape,
		"optionArgumentSeparators": listOf(stringShape), "endOfOptions": stringShape, "optionsFirst": boolShape,
	}}
	return &jsonShape{kind: jsonObject, required: []string{"command"}, fields: map[string]*jsonShape{
		"spec_version": anyShape, "command": commandShape(), "conventions": conventions,
		"$schema": anyShape, "opencli": anyShape, "info": anyShape,
	}}
}

// descriptionReader reads and checks a description file.
type descriptionReader struct {
	path     dt.RelFilepath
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
	command, _ = root.member("command")
	r.readCommand(command, "", nil)
end:
	for i := range r.problems {
		r.problems[i].File = r.path
	}
}

// readCommand reads a command and those under it. The inherited names are the
// recursive options of the commands above it.
func (r *descriptionReader) readCommand(node jsonNode, parent string, inherited []string) {
	command := describedCommand{name: node.textOf("name"), parent: parent}
	if parent != "" {
		command.name = parent + " " + command.name
	}
	options, recursive := r.readOptions(node, command.name)
	command.members = append(command.members, optionNames(node)...)
	command.members = append(command.members, r.readArguments(node, command.name)...)
	command.members = append(command.members, r.readExitCodes(node, command.name)...)
	r.checkSyntax(node, command.name)
	r.checkRules(node, command.name, slices.Concat(options, inherited))
	r.commands = append(r.commands, command)
	r.checkCommandNames(node, command.name)
	for _, child := range node.itemsOf("commands") {
		r.readCommand(child, command.name, slices.Concat(recursive, inherited))
	}
}

func optionNames(command jsonNode) (names []string) {
	for _, option := range command.itemsOf("options") {
		names = append(names, option.textOf("name"))
	}
	return names
}

// readOptions returns every name of the command's options, and those that the
// commands under it accept too.
func (r *descriptionReader) readOptions(command jsonNode, owner string) (names, recursive []string) {
	var recursiveValue jsonNode

	for _, option := range command.itemsOf("options") {
		own := allNames(option)
		names = r.addNames(names, own, option.line, owner)
		recursiveValue, _ = option.member("recursive")
		if recursiveValue.text == "true" {
			recursive = append(recursive, own...)
		}
		r.readArguments(option, owner+" "+option.textOf("name"))
	}
	return names, recursive
}

// readArguments checks the arguments of a command or an option.
func (r *descriptionReader) readArguments(node jsonNode, owner string) (names []string) {
	for _, argument := range node.itemsOf("arguments") {
		names = r.addNames(names, []string{argument.textOf("name")}, argument.line, owner)
		r.checkArity(argument, owner)
	}
	return names
}

func (r *descriptionReader) checkArity(argument jsonNode, owner string) {
	var limits [2]int
	var value jsonNode
	var found bool
	var err error

	arity, _ := argument.member("arity")
	for i, name := range []string{"minimum", "maximum"} {
		value, found = arity.member(name)
		if !found {
			// Without a maximum there is no limit.
			limits[i] = limits[0]
			continue
		}
		limits[i], err = strconv.Atoi(value.text)
		if err != nil || limits[i] < 0 {
			r.add(BadValue, value.line, owner, name+" must be a whole number, 0 or more")
			goto end
		}
	}
	if limits[1] < limits[0] {
		r.add(BadValue, arity.line, owner, "maximum is less than minimum")
	}
end:
	return
}

func (r *descriptionReader) readExitCodes(command jsonNode, owner string) (names []string) {
	for _, exit := range command.itemsOf("exitCodes") {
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
	for _, name := range []string{"options", "arguments", "rules"} {
		if len(command.itemsOf(name)) > 0 {
			r.add(FieldNotAllowed, syntax.line, owner, "a command has either syntax or "+name+", not both")
		}
	}
end:
	return
}

// checkRules reports a rule about an option that the command doesn't accept.
func (r *descriptionReader) checkRules(command jsonNode, owner string, options []string) {
	for _, rule := range command.itemsOf("rules") {
		_, conflicts := rule.member("conflicts")
		_, requires := rule.member("requires")
		option := rule.textOf("option")
		if conflicts == requires || requires != (option != "") {
			r.add(BadValue, rule.line, owner, "a rule has either conflicts, or option and requires")
			continue
		}
		named := slices.Concat(rule.textsOf("conflicts"), rule.textsOf("requires"))
		if requires {
			named = append(named, option)
		}
		for _, name := range named {
			if !slices.Contains(options, name) {
				r.add(BadValue, rule.line, owner, "a rule names "+name+", which is not an option of this command")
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

// allNames returns the name and aliases of an option or command.
func allNames(node jsonNode) []string {
	return append([]string{node.textOf("name")}, node.textsOf("aliases")...)
}

func (r *descriptionReader) add(kind ProblemKind, line int, owner, message string) {
	if owner != "" {
		owner = string(CommandContract) + " " + owner
	}
	r.problems = append(r.problems, Problem{Kind: kind, Line: line, Symbol: owner, Message: message})
}
