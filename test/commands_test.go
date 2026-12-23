package test

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

const toolDescription = `{
  "spec_version": "v0.1",
  "command": {
    "name": "tool",
    "flags": [{"name": "--dir", "aliases": ["-d"], "subcommands_inherit": true, "value": {"type": "path"}}],
    "exit_codes": [{"code": 0}, {"code": 4}],
    "commands": [
      {"name": "add", "arguments": [{"name": "files", "min": 1}],
       "flags": [{"name": "--dry-run"}, {"name": "--force"}],
       "rules": [{"conflicts": ["--dry-run", "--force"]}, {"flag": "--force", "requires": ["-d"]}]},
      {"name": "find", "syntax": "find [expression]"}
    ]
  }
}`

// command is a command entry on one line, with these members. The top command
// names the description file.
func command(name, level, members string) string {
	description := ""
	if !strings.Contains(name, " ") {
		description = `", "description": "tool.json`
	}
	return `{"kind": "command", "name": "` + name + description + `", "stability": "` + level +
		`", "since": "v0.1.0 (2026-01-02)", "members": {` + members + `}}`
}

const (
	toolMembers = `"--dir": "inherit", "exit 0": "inherit", "exit 4": "inherit"`
	addMembers  = `"files": "inherit", "--dry-run": "inherit", "--force": "inherit"`
)

func TestCommands(t *testing.T) {
	const file = contractsFile
	good := command("tool", "provisional", toolMembers) + ",\n" + command("tool add", "experimental", addMembers) + ",\n" + command("tool find", "experimental", "")
	tests := []struct {
		name    string
		entries string
		want    []string
	}{
		{"Good", good, []string{}},
		{"NoDescription", `{"kind": "command", "name": "tool", ` + jsonLevel + `}`, []string{
			file + `:4: command tool: description is required for a program's top command (missing-field)`,
		}},
		{"NoFile", `{"kind": "command", "name": "tool", "description": "nope.json", ` + jsonLevel + `}`, []string{
			file + `:4: command tool: cannot read nope.json (bad-description)`,
		}},
		{"OutsideTheModule", `{"kind": "command", "name": "tool", "description": "../tool.json", ` + jsonLevel + `}`, []string{
			file + `:4: command tool: description must be a path inside the module (bad-description)`,
		}},
		{"DescriptionTwice", strings.Replace(good, `"tool add"`, `"tool add", "description": "tool.json"`, 1), []string{
			file + `:5: command tool add: only the contract for command tool has a description (field-not-allowed)`,
		}},
		{"NoTopCommand", command("tool add", "experimental", addMembers), []string{
			file + `:4: command tool add: command tool needs a contract too, to name the file that describes both (missing-contract)`,
		}},
		{"MissingCommandAndMembers", command("tool", "provisional", `"--dir": "inherit"`) + ",\n" + command("tool add", "experimental", addMembers), []string{
			file + `:4: command tool find: needs a contract, because tool.json describes it (missing-contract)`,
			file + `:4: command tool exit 0: needs its own contract or "inherit" in members, because tool.json describes it (missing-contract)`,
			file + `:4: command tool exit 4: needs its own contract or "inherit" in members, because tool.json describes it (missing-contract)`,
		}},
		{"MoreStableThanParent", command("tool", "experimental", toolMembers) + ",\n" + command("tool add", "stable", addMembers) + ",\n" + command("tool find", "experimental", `"-x": "inherit"`) + ",\n" + command("tool remove", "experimental", ""), []string{
			file + `:5: command tool add: stable promises more than command tool, which is experimental (more-stable-than-parent)`,
			file + `:6: command tool find -x: tool.json describes no such flag, argument or exit code (unknown-member)`,
			file + `:7: command tool remove: tool.json describes no such command (unknown-member)`,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			index := load(t, map[string]string{contractsFile: contracts(tt.entries), "tool.json": toolDescription})
			assertLines(t, lint(t, index), tt.want)
		})
	}
}

func TestCommandDescriptionProblems(t *testing.T) {
	// body is a description whose command, tool, starts on line 2.
	body := func(fields string) string {
		return "{\"spec_version\": \"v0.1\", \"command\":\n{\"name\": \"tool\",\n" + fields + "}}"
	}
	tests := []struct {
		name string
		text string
		want []string
	}{
		{"NotJSON", "{\n", []string{`:2: the file is not valid JSON (malformed-file)`}},
		{"NotAnObject", "[]", []string{`:1: the file must be an object (malformed-file)`}},
		{"NoVersionOrCommand", "{}", []string{
			`:1: command is required (missing-field)`, `:1: the file needs "spec_version": "v0.1" (missing-spec-version)`,
		}},
		{"UnknownVersion", `{"spec_version": "v9.9", "command": {"name": "tool"}}`, []string{
			`:1: unknown spec version "v9.9"; this tool reads v0.1 (bad-spec-version)`,
		}},
		{"WrongTypes", body("\"flags\": {},\n\"exit_codes\": [{\"code\": \"4\"}],\n\"hidden\": 1, \"aliases\": [2]"), []string{
			`:3: flags must be a list (malformed-file)`,
			`:4: code must be a number (malformed-file)`,
			`:5: hidden must be true or false (malformed-file)`,
			`:5: each item of aliases must be text (malformed-file)`,
		}},
		{"Fields", body("\"options\": [],\n\"flags\": [{}],\n\"flags\": []"), []string{
			`:3: unknown field options (unknown-field)`,
			`:4: name is required (missing-field)`,
			`:5: flags is given twice (duplicate-field)`,
		}},
		{"NamesTwice", body("\"flags\": [{\"name\": \"-a\"}, {\"name\": \"-b\", \"aliases\": [\"-a\"]}],\n" +
			"\"arguments\": [{\"name\": \"x\"}, {\"name\": \"x\"}],\n\"exit_codes\": [{\"code\": 1}, {\"code\": 1}],\n" +
			"\"commands\": [{\"name\": \"add\"}, {\"name\": \"new\", \"aliases\": [\"add\"]}]"), []string{
			`:3: command tool: -a is given twice (duplicate-name)`,
			`:4: command tool: x is given twice (duplicate-name)`,
			`:5: command tool: exit 1 is given twice (duplicate-name)`,
			`:6: command tool: add is given twice (duplicate-name)`,
		}},
		{"Numbers", body("\"exit_codes\": [{\"code\": 1.5}],\n\"arguments\": [{\"name\": \"a\", \"min\": -1},\n" +
			"{\"name\": \"b\", \"min\": 2, \"max\": 1}, {\"name\": \"c\", \"min\": 0}, {\"name\": \"d\", \"max\": 3}],\n" +
			"\"flags\": [{\"name\": \"-a\", \"value\": {\"max\": 0}}]"), []string{
			`:3: command tool: code must be a whole number (bad-value)`,
			`:4: command tool: min must be a whole number, 0 or more (bad-value)`,
			`:5: command tool: max is less than min, which is 2 (bad-value)`,
			`:6: command tool -a: max is less than min, which is 1 (bad-value)`,
		}},
		{"SpaceInName", body("\"commands\": [\n{\"name\": \"plugin add\"}]"), []string{
			`:4: the command name "plugin add" has a space in it (bad-value)`,
		}},
		{"Rules", body("\"flags\": [{\"name\": \"-a\"}],\n\"rules\": [{\"conflicts\": [\"-a\", \"-b\"]},\n{\"flag\": \"-a\"},\n{}]"), []string{
			`:4: command tool: a rule names -b, which is not a flag of this command (bad-value)`,
			`:5: command tool: a rule has either conflicts, or flag and requires (bad-value)`,
			`:6: command tool: a rule has either conflicts, or flag and requires (bad-value)`,
		}},
		{"SyntaxAndFlags", body("\"syntax\": \"tool x\",\n\"flags\": [{\"name\": \"-a\"}]"), []string{
			`:3: command tool: a command has either syntax or flags, not both (field-not-allowed)`,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			index := load(t, map[string]string{contractsFile: contracts(command("tool", "experimental", "")), "tool.json": tt.text})
			for i := range tt.want {
				tt.want[i] = "tool.json" + tt.want[i]
			}
			assertLines(t, lint(t, index), tt.want)
		})
	}
}

var descriptionBlockRegex = regexp.MustCompile("(?s)```json\n(\\{\n  \"spec_version\": \"v0.1\",\n  \"conventions\".*?)```")

// TestCommandDescriptionExample lints the spec's example of a description.
func TestCommandDescriptionExample(t *testing.T) {
	text, err := os.ReadFile("../versions/draft.md")
	if err != nil {
		t.Fatal(err)
	}
	m := descriptionBlockRegex.FindStringSubmatch(string(text))
	if m == nil {
		t.Fatal("the spec has no example of a command description")
	}
	index := load(t, map[string]string{
		"tool.json": m[1],
		contractsFile: contracts(command("example", "experimental", `"--dir": "inherit", "exit 0": "inherit", "exit 1": "inherit"`) + ",\n" +
			command("example convert", "experimental", addMembers) + ",\n" + command("example find", "experimental", "")),
	})
	assertLines(t, lint(t, index), []string{})
}
