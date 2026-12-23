package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/stability"
)

// history is a module's repository: each release's version and files, and then
// the files that are not committed.
type history struct {
	releases []string
	before   map[string]string
	after    map[string]string
}

// writeHistory commits the files from before, tags them with every release,
// all on 2026-02-01, and leaves the files from after in the working tree.
func writeHistory(t *testing.T, h history) dt.DirPath {
	t.Helper()
	dir := writeModule(t, h.before)
	commit := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = string(dir)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com",
			"GIT_AUTHOR_DATE=2026-02-01T12:00:00Z", "GIT_COMMITTER_DATE=2026-02-01T12:00:00Z")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	commit("init", "-q")
	commit("add", "-A")
	commit("commit", "-q", "-m", "x")
	for _, release := range h.releases {
		commit("tag", release)
	}
	for name := range h.before {
		err := os.Remove(filepath.Join(string(dir), name))
		if err != nil {
			t.Fatal(err)
		}
	}
	for name, text := range h.after {
		path := filepath.Join(string(dir), name)
		err := os.MkdirAll(filepath.Dir(path), 0o755)
		if err == nil {
			err = os.WriteFile(path, []byte(text), 0o644)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func compare(t *testing.T, h history, to dt.Version) stability.Comparison {
	t.Helper()
	got, err := stability.Compare(stability.CompareArgs{Dir: writeHistory(t, h), To: to, Today: "2026-06-01"})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func compareLines(got stability.Comparison) []string {
	lines := []string{}
	for _, problem := range got.Problems {
		lines = append(lines, problem.String())
	}
	return lines
}

// goFile is a file with a declaration under a contract at a level. The
// contract starts on line 5.
func goFile(level, code string) string {
	fields := "// - Stability: " + level + "\n// - Since: v0.1.0 (2025-01-01)\n"
	if level == "obsolete" {
		fields += "// - UseInstead: G\n"
	}
	return "//stability:spec v0.1\n\npackage m\n\n// Contract:\n" + fields + code + "\n"
}

// deprecatedFile is a file with F, deprecated from a level in v1.1.0.
func deprecatedFile(from, removeAfter, more string) string {
	return "//stability:spec v0.1\n\npackage m\n\n// Contract:\n// - Stability: deprecated\n// - Since: v0.1.0 (2023-01-01)\n" +
		"// - Deprecated: v1.1.0 (2024-01-01)\n// - DeprecatedFrom: " + from + "\n// - RemoveAfter: " + removeAfter + "\n// - UseInstead: G\n" + more + "func F() {}\n"
}

func TestCompareSymbols(t *testing.T) {
	const (
		oneArg = "func F(a int) {}"
		twoArg = "func F(a, b int) {}"
		empty  = "package m\n"
	)
	signature := "changed from func(int) to func(int, int)"
	tests := []struct {
		name     string
		releases string // v1.4.0 unless given.
		before   string
		after    string
		to       dt.Version
		needs    stability.Bump
		want     []string
	}{
		{name: "Unchanged", before: goFile("stable", oneArg), after: goFile("stable", oneArg)},
		{name: "NoteOnly", before: goFile("stable", oneArg), after: strings.Replace(goFile("stable", oneArg), "func", "// - Note: Hi\nfunc", 1)},
		{name: "NoContract", before: "package m\n\n" + oneArg + "\n", after: empty},

		{name: "StableChanged", before: goFile("stable", oneArg), after: goFile("stable", twoArg), needs: "major",
			want: []string{"m.go:8: F: " + signature + "; it is stable, so this needs a major release (v2.0.0) (release-too-small)"}},
		{name: "StableChangedInMinor", before: goFile("stable", oneArg), after: goFile("stable", twoArg), to: "v1.5.0", needs: "major",
			want: []string{"m.go:8: F: " + signature + "; it is stable, so this needs a major release (v2.0.0, not v1.5.0) (release-too-small)"}},
		{name: "StableChangedInMajor", before: goFile("stable", oneArg), after: goFile("stable", twoArg), to: "v2.0.0", needs: "major"},
		{name: "ProvisionalChanged", before: goFile("provisional", oneArg), after: goFile("provisional", twoArg), needs: "major",
			want: []string{"m.go:8: F: " + signature + "; it is provisional, so this needs a major release (v2.0.0) (release-too-small)"}},
		{name: "ObsoleteChanged", before: goFile("obsolete", oneArg), after: goFile("obsolete", twoArg), needs: "major",
			want: []string{"m.go:9: F: " + signature + "; it is obsolete, so this needs a major release (v2.0.0) (release-too-small)"}},
		{name: "ExperimentalChanged", before: goFile("experimental", oneArg), after: goFile("experimental", twoArg), to: "v1.4.1", needs: "patch"},
		{name: "InternalChanged", before: goFile("internal", oneArg), after: goFile("internal", twoArg), to: "v1.4.1", needs: "patch"},
		{name: "UnstableChangedInMinor", releases: "v0.4.0", before: goFile("stable", oneArg), after: goFile("stable", twoArg), to: "v0.5.0", needs: "minor"},
		{name: "UnstableChangedInPatch", releases: "v0.4.0", before: goFile("stable", oneArg), after: goFile("stable", twoArg), to: "v0.4.1", needs: "minor",
			want: []string{"m.go:8: F: " + signature + "; it is stable, so this needs a minor release (v0.5.0, not v0.4.1) (release-too-small)"}},

		{name: "StableAddedInPatch", before: empty, after: goFile("stable", oneArg), to: "v1.4.1", needs: "minor",
			want: []string{"m.go:8: F: added; it is stable, so this needs a minor release (v1.5.0, not v1.4.1) (release-too-small)"}},
		{name: "StableAddedInUnstablePatch", releases: "v0.4.0", before: empty, after: goFile("stable", oneArg), to: "v0.4.1", needs: "patch"},
		{name: "ExperimentalAdded", before: empty, after: goFile("experimental", oneArg), to: "v1.4.1", needs: "patch"},

		{name: "StableRemoved", before: goFile("stable", oneArg), after: empty, to: "v2.0.0", needs: "major",
			want: []string{"m.go: F: removed, but it was stable in v1.4.0; put it back and deprecate it first, with 18 months of notice (removed-without-notice)"}},
		{name: "ProvisionalRemoved", before: goFile("provisional", oneArg), after: empty, needs: "minor",
			want: []string{"m.go: F: removed, but it was provisional in v1.4.0; put it back and deprecate it first, with 6 months of notice (removed-without-notice)"}},
		{name: "ObsoleteRemoved", before: goFile("obsolete", oneArg), after: empty, to: "v2.0.0", needs: "major",
			want: []string{"m.go: F: removed, but it was obsolete in v1.4.0; put it back and deprecate it first, with 18 months of notice (removed-without-notice)"}},
		{name: "ExperimentalRemoved", before: goFile("experimental", oneArg), after: empty, needs: "minor"},
		{name: "ExperimentalRemovedInPatch", before: goFile("experimental", oneArg), after: empty, to: "v1.4.1", needs: "minor",
			want: []string{"m.go: F: removed; it is experimental, so this needs a minor release (v1.5.0, not v1.4.1) (release-too-small)"}},
		{name: "InternalRemoved", before: goFile("internal", oneArg), after: empty, to: "v1.4.1", needs: "patch"},

		{name: "DeprecatedRemoved", releases: "v1.1.0 v1.2.0 v1.4.0", before: deprecatedFile("stable", "2025-07-01", ""), after: empty, to: "v2.0.0", needs: "major"},
		{name: "DeprecatedRemovedInMinor", releases: "v1.1.0 v1.2.0 v1.4.0", before: deprecatedFile("stable", "2025-07-01", ""), after: empty, needs: "major",
			want: []string{"m.go: F: removed; it is stable, so this needs a major release (v2.0.0) (release-too-small)"}},
		{name: "DeprecatedProvisionalRemovedInMinor", releases: "v1.1.0 v1.2.0", before: deprecatedFile("provisional", "2025-07-01", ""), after: empty, needs: "minor"},
		{name: "DeprecatedRemovedTooSoon", releases: "v1.1.0 v1.2.0", before: deprecatedFile("stable", "2026-06-02", ""), after: empty, to: "v2.0.0", needs: "major",
			want: []string{"m.go: F: removed, but its contract keeps it until 2026-06-02 (removed-too-soon)"}},
		{name: "DeprecatedRemovedAfterOneRelease", releases: "v1.1.0 v1.1.1", before: deprecatedFile("provisional", "2025-07-01", ""), after: empty, needs: "minor",
			want: []string{"m.go: F: removed, but it must stay for 2 minor releases after v1.1.0, and this is number 1 (removed-too-soon)"}},
		{name: "DeprecatedRemovedBeforeRemoveVersion", releases: "v1.1.0 v1.2.0", before: deprecatedFile("provisional", "2025-07-01", "// - RemoveVersion: v2.0.0\n"), after: empty, needs: "minor",
			want: []string{"m.go: F: removed, but its contract keeps it until v2.0.0 (removed-too-soon)"}},
		{name: "DeprecatedExperimentalRemoved", releases: "v1.1.0", before: deprecatedFile("experimental", "2024-02-01", ""), after: empty, needs: "minor"},
		{name: "DeprecatedChanged", releases: "v1.2.0", before: deprecatedFile("stable", "2026-07-01", ""), after: strings.Replace(deprecatedFile("stable", "2026-07-01", ""), "F()", "F(a int)", 1), needs: "major",
			want: []string{"m.go:12: F: changed from func() to func(int); it is stable, so this needs a major release (v2.0.0) (release-too-small)"}},

		{name: "Promoted", before: goFile("experimental", oneArg), after: goFile("stable", oneArg), needs: "minor"},
		{name: "StableToObsolete", before: goFile("stable", oneArg), after: goFile("obsolete", oneArg), needs: "minor"},
		{name: "Lowered", before: goFile("stable", oneArg), after: goFile("experimental", oneArg), to: "v2.0.0", needs: "minor",
			want: []string{"m.go:8: F: was stable in v1.4.0 and is experimental now; to stop promising it, deprecate it (promise-lowered)"}},
		{name: "ExperimentalToInternal", before: goFile("experimental", oneArg), after: goFile("internal", oneArg), needs: "patch"},
		{name: "ContractDropped", before: goFile("provisional", oneArg), after: "package m\n\n" + oneArg + "\n", needs: "minor",
			want: []string{"m.go:3: F: was provisional in v1.4.0 and has no contract now (promise-lowered)"}},
		{name: "Deprecated", releases: "v1.0.0", before: goFile("stable", "func F() {}"),
			after: strings.Replace(deprecatedFile("stable", "2028-01-01", ""), "v1.1.0 (2024-01-01)", "v1.1.0 (2026-06-01)", 1), needs: "minor"},
		{name: "DeprecatedWrongly", before: goFile("stable", "func F() {}"), after: deprecatedFile("experimental", "2024-02-01", ""), needs: "minor", want: []string{
			"m.go:12: F: deprecated from experimental, but it was stable in v1.4.0 (notice-changed)",
			"m.go:12: F: deprecated in v1.1.0 (2024-01-01), but it wasn't deprecated yet in v1.4.0 (2026-02-01) (notice-changed)",
		}},
		{name: "NoticeShortened", before: deprecatedFile("stable", "2027-01-01", "// - RemoveVersion: v3.0.0\n"),
			after: strings.Replace(deprecatedFile("provisional", "2026-07-01", "// - RemoveVersion: v2.0.0\n"), "v1.1.0 (2024-01-01)", "v1.0.0 (2024-01-01)", 1), needs: "minor", want: []string{
				"m.go:13: F: RemoveAfter is 2026-07-01, but it was 2027-01-01 in v1.4.0 (notice-changed)",
				"m.go:13: F: RemoveVersion is v2.0.0, but it was v3.0.0 in v1.4.0 (notice-changed)",
				"m.go:13: F: deprecated from provisional, but it was deprecated from stable in v1.4.0 (notice-changed)",
				"m.go:13: F: deprecated in v1.0.0 (2024-01-01), but it was deprecated in v1.1.0 (2024-01-01) in v1.4.0 (notice-changed)",
			}},
		{name: "NoticeExtended", before: deprecatedFile("stable", "2027-01-01", ""), after: deprecatedFile("stable", "2028-01-01", ""), needs: "minor"},

		{name: "FieldRemoved", before: goFile("stable", "type T struct {\n\t// Contract: inherit\n\tA int\n\t// Contract: inherit\n\tB int\n}"),
			after: goFile("stable", "type T struct {\n\t// Contract: inherit\n\tA string\n}"), to: "v2.0.0", needs: "major", want: []string{
				"m.go: T.B: removed, but it was stable in v1.4.0; put it back and deprecate it first, with 18 months of notice (removed-without-notice)",
			}},
		{name: "FieldChanged", before: goFile("stable", "type T struct {\n\t// Contract: inherit\n\tA int\n}"),
			after: goFile("stable", "type T struct {\n\t// Contract: inherit\n\tA string\n}"), needs: "major", want: []string{
				"m.go:10: T.A: changed from int to string; it is stable, so this needs a major release (v2.0.0) (release-too-small)",
			}},
		{name: "TypeRemovedOnce", before: goFile("stable", "type T struct {\n\t// Contract: inherit\n\tA int\n}"), after: empty, needs: "major", want: []string{
			"m.go: T: removed, but it was stable in v1.4.0; put it back and deprecate it first, with 18 months of notice (removed-without-notice)",
		}},
		{name: "TypeLoweredOnce", before: goFile("stable", "type T struct {\n\t// Contract: inherit\n\tA int\n}"),
			after: goFile("internal", "type T struct {\n\t// Contract: inherit\n\tA int\n}"), needs: "minor", want: []string{
				"m.go:8: T: was stable in v1.4.0 and is internal now; to stop promising it, deprecate it (promise-lowered)",
			}},
		{name: "NoLongerComparable", before: goFile("stable", "type T struct {\n\ta int\n}"), after: goFile("stable", "type T struct {\n\ta []int\n}"), needs: "major", want: []string{
			"m.go:8: T: old is comparable, new is not; it is stable, so this needs a major release (v2.0.0) (release-too-small)",
		}},
		{name: "InterfaceMethodAdded", before: goFile("stable", "type I interface {\n\t// Contract: inherit\n\tA()\n}"),
			after: goFile("stable", "type I interface {\n\t// Contract: inherit\n\tA()\n\t// Contract: inherit\n\tB()\n}"), needs: "major", want: []string{
				"m.go:8: I: I.B: added; it is stable, so this needs a major release (v2.0.0) (release-too-small)",
			}},
		{name: "PointerMethodChanged", before: goFile("experimental", "type T[K any] struct{}") + "\n// Contract:\n// - Stability: internal\n// - Since: v0.1.0 (2025-01-01)\nfunc (*T[K]) M() {}\n",
			after: goFile("experimental", "type T[K any] struct{}") + "\n// Contract:\n// - Stability: internal\n// - Since: v0.1.0 (2025-01-01)\nfunc (*T[K]) M(int) {}\n", needs: "patch"},
		{name: "ConstantChanged", before: goFile("stable", "const C = 1"), after: goFile("stable", "const C = 2"), needs: "major", want: []string{
			"m.go:8: C: value changed from 1 to 2; it is stable, so this needs a major release (v2.0.0) (release-too-small)",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			releases := strings.Fields(tt.releases)
			if len(releases) == 0 {
				releases = []string{"v1.4.0"}
			}
			got := compare(t, history{releases, map[string]string{"m.go": tt.before}, map[string]string{"m.go": tt.after}}, tt.to)
			if tt.want == nil {
				tt.want = []string{}
			}
			assertLines(t, compareLines(got), tt.want)
			if got.Needs != tt.needs {
				t.Errorf("needs %q, want %q; changes %+v", got.Needs, tt.needs, got.Changes)
			}
		})
	}
}

func TestComparePlatforms(t *testing.T) {
	t.Parallel()
	const spec = "//stability:spec v0.1\n\npackage m\n\n"
	const body = "// Contract:\n// - Stability: stable\n// - Since: v0.1.0 (2025-01-01)\nfunc F() {}\n"
	got := compare(t, history{[]string{"v1.0.0"},
		map[string]string{"f_linux.go": spec + body, "f_windows.go": spec + body, "m.go": "package m\n"},
		map[string]string{"f_linux.go": spec + body, "f_windows.go": spec + strings.Replace(body, "F()", "F(a int)", 1), "m.go": "package m\n"},
	}, "")
	assertLines(t, compareLines(got), []string{
		"f_linux.go:8: F: changed from func() to func(int); it is stable, so this needs a major release (v2.0.0) (release-too-small)",
	})
}

func TestCompareEntries(t *testing.T) {
	const file = contractsFile
	const needsMajor = "; it is stable, so this needs a major release (v2.0.0) (release-too-small)"
	const removed = " in v1.4.0; put it back and deprecate it first, with 18 months of notice (removed-without-notice)"
	const level = `"stability": "stable", "since": "v0.1.0 (2026-01-02)"`
	source := func(text string) string {
		return "package m\n\nimport (\n\t\"errors\"\n\t\"os\"\n)\n\nvar a = errors.New(\"" + text + "\")\nvar b = os.Getenv(\"HOME\")\n"
	}
	text := func(name, text string) string {
		return contracts(`{"kind": "text", "name": "` + name + `", ` + level + `, "members": {"` + text + `": "inherit"}}`)
	}
	env := contracts(`{"kind": "env", "name": "HOME", ` + level + `}`)
	protocol := `{"kind": "protocol", "name": "ext/1", ` + level + `}`
	// format returns the contracts for a format whose schema is a.json.
	format := func(direction, more, members string) string {
		return contracts(protocol + ",\n" + `{"kind": "format", "name": "f", "schema": "a.json", "direction": "` + direction + `", ` + more + level + `, "members": {` + members + `}}`)
	}
	schema := func(field, required string) string {
		return `{"type": "object", "properties": {"a": ` + field + `}, "required": [` + required + `]}`
	}
	member := `"/a": "inherit"`
	// tool is a program whose one command has these fields.
	tool := func(fields string) string {
		return `{"spec_version": "v0.1", "command": {"name": "tool", ` + fields + `}}`
	}
	command := func(members string) string {
		return contracts(`{"kind": "command", "name": "tool", "description": "tool.json", ` + level + `, "members": {` + members + `}}`)
	}
	flag := `"--a": "inherit"`
	tests := []struct {
		name          string
		before, after map[string]string
		want          []string
	}{
		{"TextReworded", map[string]string{"a.go": source("one"), file: text("m", "one")}, map[string]string{"a.go": source("won"), file: text("m", "won")}, []string{
			file + ":4: text m one: the text was reworded or removed" + needsMajor,
		}},
		{"TextMoved", map[string]string{"a.go": source("one"), file: text("m", "one")}, map[string]string{"a.go": source("one"), file: text("n", "one")}, nil},
		{"TextContractDropped", map[string]string{"a.go": source("one"), file: text("m", "one")}, map[string]string{"a.go": source("one"), file: contracts("")}, []string{
			file + ": text m one: was stable in v1.4.0 and has no contract now (promise-lowered)",
		}},
		{"EnvRemoved", map[string]string{file: env}, map[string]string{file: contracts("")}, []string{file + ": env HOME: removed, but it was stable" + removed}},
		{"EnvContractDropped", map[string]string{"a.go": source("one"), file: env}, map[string]string{"a.go": source("one"), file: contracts("")}, []string{
			file + ": env HOME: was stable in v1.4.0 and has no contract now (promise-lowered)",
		}},
		{"ProtocolRemoved", map[string]string{file: contracts(protocol)}, map[string]string{file: contracts("")}, []string{file + ": protocol ext/1: removed, but it was stable" + removed}},
		{"FileRemoved", map[string]string{file: contracts(protocol)}, map[string]string{}, []string{file + ": protocol ext/1: removed, but it was stable" + removed}},

		{"FieldRemoved", map[string]string{"a.json": schema("{}", ""), file: format("written", "", member)}, map[string]string{"a.json": `{"type": "object"}`, file: format("written", "", "")}, []string{
			file + ":5: format f /a: removed, but it was stable" + removed,
		}},
		{"FormatDirection", map[string]string{"a.json": `{"type": "object"}`, file: format("written", "", "")}, map[string]string{"a.json": `{"type": "object"}`, file: format("read", "", "")}, []string{
			file + ":5: format f: direction changed from written to read" + needsMajor,
		}},
		{"FormatDirectionBoth", map[string]string{"a.json": `{"type": "object"}`, file: format("written", "", "")}, map[string]string{"a.json": `{"type": "object"}`, file: format("both", "", "")}, nil},
		{"FormatLeavesProtocol", map[string]string{"a.json": `{"type": "object"}`, file: format("written", `"protocols": ["ext/1"], `, "")}, map[string]string{"a.json": `{"type": "object"}`, file: format("written", "", "")}, []string{
			file + ":5: format f: no longer part of protocol ext/1" + needsMajor,
		}},
		{"ProtocolBroken", map[string]string{"a.json": schema(`{"type": "string"}`, ""), file: format("written", `"protocols": ["ext/1"], `, member)},
			map[string]string{"a.json": schema(`{"type": "number"}`, ""), file: format("written", `"protocols": ["ext/1"], `, member)}, []string{
				file + ":5: format f /a: type changed from string to number; this breaks protocol ext/1, so leave the format as it was and make the change in a new version of the protocol (protocol-broken)",
			}},

		{"FlagRemoved", map[string]string{"tool.json": tool(`"flags": [{"name": "--a"}]`), file: command(flag)}, map[string]string{"tool.json": tool(`"flags": []`), file: command("")}, []string{
			file + ":4: command tool --a: removed, but it was stable" + removed,
		}},
		{"FlagRenamed", map[string]string{"tool.json": tool(`"flags": [{"name": "--a"}]`), file: command(flag)},
			map[string]string{"tool.json": tool(`"flags": [{"name": "--b", "aliases": ["--a"]}]`), file: command(`"--b": "inherit"`)}, nil},
		{"ArgumentRenamed", map[string]string{"tool.json": tool(`"arguments": [{"name": "x"}]`), file: command(`"x": "inherit"`)},
			map[string]string{"tool.json": tool(`"arguments": [{"name": "y"}]`), file: command(`"y": "inherit"`)}, nil},
		{"FlagContractDropped", map[string]string{"tool.json": tool(`"flags": [{"name": "--a"}]`), file: command(flag)}, map[string]string{"tool.json": tool(`"flags": [{"name": "--a"}]`), file: command("")}, []string{
			file + ":4: command tool --a: was stable in v1.4.0 and has no contract now (promise-lowered)",
		}},
		{"ExitCodeRemoved", map[string]string{"tool.json": tool(`"exit_codes": [{"code": 3}]`), file: command(`"exit 3": "inherit"`)}, map[string]string{"tool.json": tool(`"exit_codes": []`), file: command("")}, []string{
			file + ":4: command tool exit 3: removed, but it was stable" + removed,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.want == nil {
				tt.want = []string{}
			}
			assertLines(t, compareLines(compare(t, history{[]string{"v1.4.0"}, tt.before, tt.after}, "")), tt.want)
		})
	}

	// Each change to a field is judged for a format that is only read and one
	// that is only written.
	fields := []struct {
		name            string
		before, after   string
		message         string
		written, readBy bool // Whether it breaks one that is written, or read.
	}{
		{"TypeChanged", schema(`{"type": "string"}`, ""), schema(`{"type": "boolean"}`, ""), "type changed from string to boolean", true, true},
		{"TypeWidened", schema(`{"type": "string"}`, ""), schema(`{"type": ["string", "null"]}`, ""), "type changed from string to null or string", true, false},
		{"IntegerToNumber", schema(`{"type": "integer"}`, ""), schema(`{"type": "number"}`, ""), "type changed from integer to number", true, false},
		{"ValueAdded", schema(`{"enum": ["x"]}`, ""), schema(`{"enum": ["x", "y"]}`, ""), `allowed values changed from "x" to "x" or "y"`, true, false},
		{"ValueDropped", schema(`{"enum": ["x", "y"]}`, ""), schema(`{"const": "x"}`, ""), `allowed values changed from "x" or "y" to "x"`, false, true},
		{"OpenList", schema(`{"anyOf": [{"enum": ["x"]}, {"type": "string"}]}`, ""), schema(`{"anyOf": [{"enum": ["x", "y"]}, {"type": "string"}]}`, ""), "", false, false},
		{"Required", schema(`{}`, ""), schema(`{}`, `"a"`), "is required now", false, true},
		{"Optional", schema(`{}`, `"a"`), schema(`{}`, ""), "is no longer always written", true, false},
		{"Items", schema(`{"items": {"type": "string"}}`, ""), schema(`{"items": {"type": "null"}}`, ""), "/a/*: type changed from string to null", true, true},
		{"Reference", `{"properties": {"a": {"$ref": "#/$defs/x"}}, "$defs": {"x": {"type": "string"}}}`, schema(`{"allOf": [{"type": "string"}]}`, ""), "", false, false},
	}
	for _, tt := range fields {
		for direction, breaks := range map[string]bool{"written": tt.written, "read": tt.readBy, "both": tt.written || tt.readBy} {
			t.Run(tt.name+"/"+direction, func(t *testing.T) {
				t.Parallel()
				contractsText := format(direction, "", member)
				got := compareLines(compare(t, history{[]string{"v1.4.0"}, map[string]string{"a.json": tt.before, file: contractsText}, map[string]string{"a.json": tt.after, file: contractsText}}, ""))
				want := []string{}
				if breaks {
					want = append(want, file+":5: format f /a: "+tt.message+needsMajor)
				}
				assertLines(t, got, want)
			})
		}
	}
	t.Run("NewRequiredField", func(t *testing.T) {
		t.Parallel()
		got := compareLines(compare(t, history{[]string{"v1.4.0"}, map[string]string{"a.json": `{"type": "object"}`, file: format("read", "", "")},
			map[string]string{"a.json": schema("{}", `"a"`), file: format("read", "", member)}}, ""))
		assertLines(t, got, []string{file + ":5: format f: requires a new field, /a" + needsMajor})
	})

	commands := []struct {
		name, before, after string
		member              string // The one that changes, if not the command.
		message             string // Empty when nothing breaks.
	}{
		{"AliasRemoved", `"flags": [{"name": "--a", "aliases": ["-a"]}]`, `"flags": [{"name": "--a"}]`, " --a", "alias -a was removed"},
		{"FlagRequired", `"flags": [{"name": "--a"}]`, `"flags": [{"name": "--a", "required": true}]`, " --a", "is required now"},
		{"NotRepeatable", `"flags": [{"name": "--a", "repeatable": true}]`, `"flags": [{"name": "--a"}]`, " --a", "can no longer be repeated"},
		{"NotInherited", `"flags": [{"name": "--a", "subcommands_inherit": true}]`, `"flags": [{"name": "--a"}]`, " --a", "is no longer accepted by subcommands"},
		{"TakesValue", `"flags": [{"name": "--a"}]`, `"flags": [{"name": "--a", "value": {}}]`, " --a", "takes a value now"},
		{"NoValue", `"flags": [{"name": "--a", "value": {}}]`, `"flags": [{"name": "--a"}]`, " --a", "no longer takes a value"},
		{"ValueType", `"flags": [{"name": "--a", "value": {"type": "x"}}]`, `"flags": [{"name": "--a", "value": {"type": "y"}}]`, " --a", `type changed from "x" to "y"`},
		{"Default", `"flags": [{"name": "--a", "value": {"default": 1}}]`, `"flags": [{"name": "--a", "value": {"default": 2}}]`, " --a", "default changed from 1 to 2"},
		{"ValuesDropped", `"flags": [{"name": "--a", "value": {"accepted_values": ["x", "y"]}}]`, `"flags": [{"name": "--a", "value": {"accepted_values": ["x"]}}]`, " --a", "accepted values changed from x or y to x"},
		{"ValuesAdded", `"flags": [{"name": "--a", "value": {"accepted_values": ["x"]}}]`, `"flags": [{"name": "--a", "value": {"accepted_values": ["x", "y"]}}]`, " --a", ""},
		{"Min", `"flags": [{"name": "--a", "value": {"min": 1}}]`, `"flags": [{"name": "--a", "value": {"min": 2}}]`, " --a", "takes at least 2 values now, not 1"},
		{"Max", `"flags": [{"name": "--a", "value": {"min": 1}}]`, `"flags": [{"name": "--a", "value": {"min": 1, "max": 3}}]`, " --a", "takes at most 3 now, and took any number"},
		{"NewRequiredFlag", `"flags": []`, `"flags": [{"name": "--b", "required": true}]`, "", "requires a new flag, --b"},
		{"NewArgument", `"arguments": []`, `"arguments": [{"name": "x", "required": true}]`, "", "requires a new argument, x"},
		{"NewOptionalArgument", `"arguments": []`, `"arguments": [{"name": "x"}]`, "", ""},
		{"NewRule", `"flags": [{"name": "--a"}, {"name": "--b"}]`, `"flags": [{"name": "--a"}, {"name": "--b"}], "rules": [{"conflicts": ["--b", "--a"]}]`, "", "has a new rule: --a conflicts with --b"},
		{"NewRequires", `"flags": [{"name": "--a"}]`, `"flags": [{"name": "--a"}, {"name": "--c"}], "rules": [{"flag": "--a", "requires": ["--c"]}]`, "", "has a new rule: --a requires --c"},
		{"RuleForNewFlag", `"flags": [{"name": "--a"}]`, `"flags": [{"name": "--a"}, {"name": "--c"}], "rules": [{"conflicts": ["--a", "--c"]}]`, "", ""},
		{"Syntax", `"syntax": "tool x"`, `"syntax": "tool y"`, "", `syntax changed from "tool x" to "tool y"`},
	}
	members := `"--a": "inherit", "--b": "inherit", "--c": "inherit", "x": "inherit"`
	for _, tt := range commands {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// Members the tool doesn't have are for lint to report.
			got := compareLines(compare(t, history{[]string{"v1.4.0"}, map[string]string{"tool.json": tool(tt.before), file: command(members)}, map[string]string{"tool.json": tool(tt.after), file: command(members)}}, ""))
			want := []string{}
			if tt.message != "" {
				want = append(want, file+":4: command tool"+tt.member+": "+tt.message+needsMajor)
			}
			assertLines(t, got, want)
		})
	}
	t.Run("ArgumentsSwapped", func(t *testing.T) {
		t.Parallel()
		entries := command(`"x": "inherit", "y": "inherit"`)
		got := compareLines(compare(t, history{[]string{"v1.4.0"}, map[string]string{"tool.json": tool(`"arguments": [{"name": "x"}, {"name": "y"}]`), file: entries},
			map[string]string{"tool.json": tool(`"arguments": [{"name": "y"}, {"name": "x"}]`), file: entries}}, ""))
		assertLines(t, got, []string{
			file + ":4: command tool x: moved from place 1 to 2" + needsMajor,
			file + ":4: command tool y: moved from place 2 to 1" + needsMajor,
		})
	})
	t.Run("Conventions", func(t *testing.T) {
		t.Parallel()
		text := func(conventions string) string {
			return `{"spec_version": "v0.1", "conventions": {` + conventions + `}, "command": {"name": "tool"}}`
		}
		got := compareLines(compare(t, history{[]string{"v1.4.0"},
			map[string]string{"tool.json": text(`"value_separators": [" ", "="], "group_flags": true, "flag_terminator": "--"`), file: command("")},
			map[string]string{"tool.json": text(`"value_separators": ["="], "flags_first": true`), file: command("")}}, ""))
		assertLines(t, got, []string{
			file + `:4: command tool: value separator " " was removed` + needsMajor,
			file + `:4: command tool: flags can no longer be grouped` + needsMajor,
			file + `:4: command tool: flags must come first now` + needsMajor,
			file + `:4: command tool: flag terminator "--" was removed` + needsMajor,
		})
	})
	t.Run("Subcommands", func(t *testing.T) {
		t.Parallel()
		entry := func(name, description, members string) string {
			return `{"kind": "command", "name": "` + name + `", ` + description + level + `, "members": {` + members + `}}`
		}
		top := entry("tool", `"description": "tool.json", `, "")
		got := compareLines(compare(t, history{[]string{"v1.4.0"},
			map[string]string{"tool.json": tool(`"commands": [{"name": "add", "aliases": ["a"]}, {"name": "old"}, {"name": "gone", "flags": [{"name": "--a"}]}]`),
				file: contracts(top + ",\n" + entry("tool add", "", "") + ",\n" + entry("tool old", "", "") + ",\n" + entry("tool gone", "", flag))},
			map[string]string{"tool.json": tool(`"commands": [{"name": "add"}, {"name": "new", "aliases": ["old"]}]`),
				file: contracts(top + ",\n" + entry("tool add", "", "") + ",\n" + entry("tool new", "", ""))}}, ""))
		assertLines(t, got, []string{
			file + ": command tool gone: removed, but it was stable" + removed,
			file + ":5: command tool add: alias a was removed" + needsMajor,
		})
	})
}

func TestCompareReleases(t *testing.T) {
	before := map[string]string{"m.go": goFile("stable", "func F() {}")}
	after := map[string]string{"m.go": goFile("stable", "func F(a int) {}")}

	t.Run("NoRelease", func(t *testing.T) {
		got := compare(t, history{nil, before, after}, "")
		if got.From != nil || len(got.Problems) > 0 {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("PicksTheLatestEarlierOne", func(t *testing.T) {
		h := history{[]string{"v1.2.0", "v1.10.0", "v1.11.0-rc.1", "other/v3.0.0"}, before, before}
		for to, want := range map[dt.Version]dt.Version{"": "v1.10.0", "v1.10.0": "v1.2.0"} {
			got := compare(t, h, to)
			if got.From.Version != want || got.From.Date != "2026-02-01" || got.Contracts != 1 {
				t.Errorf("to %q: got %+v, want %s", to, got, want)
			}
		}
	})
	t.Run("Errors", func(t *testing.T) {
		dir := writeHistory(t, history{[]string{"v1.2.0"}, before, after})
		for _, args := range []stability.CompareArgs{
			{Dir: dir, From: "v1.1.0"},
			{Dir: dir, From: "v1.2.0", To: "v1.2.0"},
			{Dir: writeModule(t, before)},
		} {
			_, err := stability.Compare(args)
			if err == nil {
				t.Errorf("no error for %+v", args)
			}
		}
	})
	t.Run("ShallowClone", func(t *testing.T) {
		dir := writeHistory(t, history{nil, before, before})
		git(t, string(dir), "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "y")
		clone := t.TempDir()
		git(t, clone, "clone", "-q", "--depth", "1", "file://"+string(dir), "m")
		_, err := stability.Compare(stability.CompareArgs{Dir: dt.DirPath(filepath.Join(clone, "m"))})
		if err == nil || !strings.Contains(err.Error(), "shallow") {
			t.Errorf("got %v", err)
		}
	})
	t.Run("ModuleInSubdirectory", func(t *testing.T) {
		mod := "module example.com/m/sub\n\ngo 1.27.0\n"
		dir := writeHistory(t, history{[]string{"sub/v1.0.0", "v7.0.0"},
			map[string]string{"sub/go.mod": mod, "sub/m.go": before["m.go"]}, map[string]string{"sub/go.mod": mod, "sub/m.go": after["m.go"]}})
		status := git(t, string(dir), "status", "--porcelain")
		got, err := stability.Compare(stability.CompareArgs{Dir: dt.DirPath(filepath.Join(string(dir), "sub"))})
		if err != nil {
			t.Fatal(err)
		}
		if got.From.Version != "v1.0.0" || len(got.Problems) != 1 {
			t.Errorf("got %+v", got)
		}
		if git(t, string(dir), "status", "--porcelain") != status {
			t.Error("Compare changed the repository")
		}
	})
}

func TestCompareCommand(t *testing.T) {
	before := map[string]string{"m.go": goFile("stable", "func F() {}")}
	after := map[string]string{"m.go": goFile("stable", "func F(a int) {}")}
	dir := writeHistory(t, history{[]string{"v1.2.0"}, before, after})
	tests := []struct {
		name  string
		dir   dt.DirPath
		words []string
		exit  int
		want  string
	}{
		{"Broken", dir, []string{"compare"}, cliutil.ExitKnownRuntimeError, "/m.go:8: F: changed from func() to func(int); it is stable, so this needs a major release (v2.0.0) (release-too-small)\n" +
			"compared with v1.2.0, which has 1 contract: 1 change, which needs at least a major release\n"},
		{"Major", dir, []string{"compare", "--from", "v1.2.0", "--release", "v2.0.0"}, 0, "compared with v1.2.0, which has 1 contract: 1 change, which needs at least a major release\n"},
		{"Unchanged", writeHistory(t, history{[]string{"v1.2.0"}, before, before}), []string{"compare"}, 0, "compared with v1.2.0, which has 1 contract: nothing with a contract changed\n"},
		{"NoRelease", writeHistory(t, history{nil, before, after}), []string{"compare"}, 0, "ok: there is no earlier release to compare with\n"},
		{"BadVersion", dir, []string{"compare", "--release", "2"}, cliutil.ExitKnownRuntimeError, ""},
		{"JSON", dir, []string{"compare", "--json"}, cliutil.ExitKnownRuntimeError, `"needs": "major"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := run(t, tt.dir, tt.words...)
			if got.ExitCode != tt.exit {
				t.Errorf("exit %d, want %d: %s", got.ExitCode, tt.exit, got.Stderr)
			}
			if !strings.Contains(got.Stdout, tt.want) {
				t.Errorf("got:\n%s\nwant:\n%s", got.Stdout, tt.want)
			}
		})
	}
}
