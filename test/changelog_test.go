package test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/stability"
)

const (
	changelogDate = "2026-06-01"
	spelled       = "// - Since: v0.1.0 (2025-01-01)\n"
)

// changelogBefore and changelogAfter differ in every way an entry can say.
var (
	changelogBefore = "//stability:spec v0.1\n\npackage m\n\n" +
		"// Contract:\n// - Stability: experimental\n" + spelled + "func Changed(a int) {}\n\n" +
		"// Contract:\n// - Stability: internal\n" + spelled + "func Gone() {}\n\n" +
		"// Contract:\n// - Stability: provisional\n" + spelled + "func Old() {}\n"
	changelogAfter = "//stability:spec v0.1\n\npackage m\n\n" +
		"// Contract:\n// - Stability: experimental\n" + spelled + "func Changed(a *int) {}\n\n" +
		"// Contract:\n// - Stability: deprecated\n" + spelled +
		"// - Deprecated: v1.5.0 (2026-06-01)\n// - DeprecatedFrom: provisional\n// - RemoveAfter: 2027-01-01\n// - UseInstead: New\nfunc Old() {}\n\n" +
		"// Contract:\n// - Stability: stable\n" + spelled + "type New struct {\n\t// Contract: inherit\n\tField int\n}\n"
)

const allDrafted = "### Added\n\n- `m.New` (stable) - added\n\n" +
	"### Changed\n\n- `m.Changed` (experimental) - breaking: changed from func(int) to func(\\*int)\n\n" +
	"### Deprecated\n\n- `m.Old` (provisional) - deprecated, use New instead; it stays until at least 2027-01-01\n\n" +
	"### Removed\n\n- `m.Gone` (internal) - removed\n"

func changelogComparison(t *testing.T, to dt.Version) stability.Comparison {
	t.Helper()
	return compare(t, history{[]string{"v1.4.0"}, map[string]string{"m.go": changelogBefore}, map[string]string{"m.go": changelogAfter}}, to)
}

func problemLines(problems []stability.Problem) []string {
	return compareLines(stability.Comparison{Problems: problems})
}

func TestChangelogProblems(t *testing.T) {
	const all = "- `New`\n- `m.Changed()`: **new** type\n- ``Gone``\n- `example.com/m.Old`\n"
	missing := func(line string) []string {
		return []string{
			"CHANGELOG.md" + line + ": m.Changed: changed since v1.4.0 and has no entry: breaking: changed from func(int) to func(*int) (missing-entry)",
			"CHANGELOG.md" + line + ": m.Gone: changed since v1.4.0 and has no entry: removed (missing-entry)",
			"CHANGELOG.md" + line + ": m.New: changed since v1.4.0 and has no entry: added (missing-entry)",
			"CHANGELOG.md" + line + ": m.Old: changed since v1.4.0 and has no entry: deprecated, use New instead; it stays until at least 2027-01-01 (missing-entry)",
		}
	}
	tests := []struct {
		name, text string
		to         dt.Version
		want       []string
	}{
		{"NoFile", "", "", missing("")},
		{"Unreleased", "# Changelog\n\n## Unreleased\n\n" + all, "", nil},
		{"KeepAChangelogStyle", "## [Unreleased]\n" + all + "\n## [1.4.0] - 2026-02-01\n", "", nil},
		{"PlannedVersion", "## v1.5.0 (2026-06-01)\n" + all, "", nil},
		{"PlannedVersionGiven", "## [1.5.0] - 2026-06-01\n" + all, "v1.5.0", nil},
		{"PlannedVersionTooSmall", "\n## v1.4.1\n" + all, "", []string{"CHANGELOG.md:2: v1.4.1 is too small; the changes since v1.4.0 need at least v1.5.0 (wrong-heading)"}},
		{"UnreleasedAtRelease", "## Unreleased\n" + all, "v1.5.0", []string{"CHANGELOG.md:1: rename ## Unreleased to ## v1.5.0 before you tag the release (wrong-heading)"}},
		{"EntriesInAnOldRelease", "## Unreleased\n\n## v1.4.0 (2026-02-01)\n" + all, "", missing(":1")},
		{"EntriesForAnotherVersion", "## v1.6.0\n" + all, "v1.5.0", missing("")},
		{"HeadingInCode", "## Unreleased\n```\n## v1.0.0\n```\n" + all, "", nil},
		{"NameOutsideCode", "## Unreleased\nNew, Changed, Gone and Old. The `a` New `b` too.\n", "", missing(":1")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.want == nil {
				tt.want = []string{}
			}
			assertLines(t, problemLines(changelogComparison(t, tt.to).CheckChangelog([]byte(tt.text), changelogDate).Problems), tt.want)
		})
	}
}

func TestChangelogDraft(t *testing.T) {
	tests := []struct {
		name, before, after string
		to                  dt.Version
	}{
		{"NoFile", "", "# Changelog\n\n## Unreleased\n\n" + allDrafted, ""},
		{"NoFileForARelease", "", "# Changelog\n\n## v1.5.0 (2026-06-01)\n\n" + allDrafted, "v1.5.0"},
		{"NoSection", "# Changes\n\nHello.\n", "# Changes\n\nHello.\n\n## Unreleased\n\n" + allDrafted, ""},
		{"BeforeTheLastRelease", "# Changes\n\n## v1.4.0\n\n- x\n", "# Changes\n\n## Unreleased\n\n" + allDrafted + "\n## v1.4.0\n\n- x\n", ""},
		{"IntoGroups", "## v1.5.0\n\n### Added\n\n- `m.Other`\n\n### Removed\n\n### Fixed\n\n- x\n\n## v1.4.0\n",
			"## v1.5.0\n\n### Added\n\n- `m.Other`\n- `m.New` (stable) - added\n\n### Removed\n\n- `m.Gone` (internal) - removed\n\n### Fixed\n\n- x\n\n" +
				"### Changed\n\n- `m.Changed` (experimental) - breaking: changed from func(int) to func(\\*int)\n\n" +
				"### Deprecated\n\n- `m.Old` (provisional) - deprecated, use New instead; it stays until at least 2027-01-01\n\n## v1.4.0\n", ""},
		{"WindowsLines", "## Unreleased\r\n", strings.ReplaceAll("## Unreleased\n\n"+allDrafted, "\n", "\r\n"), ""},
		{"OnlyWhatIsMissing", "## Unreleased\n\n- `New` `Changed` `Old`\n", "## Unreleased\n\n- `New` `Changed` `Old`\n\n### Removed\n\n- `m.Gone` (internal) - removed\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			comparison := changelogComparison(t, tt.to)
			got := string(comparison.CheckChangelog([]byte(tt.before), changelogDate).Content)
			if got != tt.after {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.after)
			}
			again := comparison.CheckChangelog([]byte(got), changelogDate)
			if again.Entries > 0 || string(again.Content) != got {
				t.Errorf("the draft leaves %v", again.Problems)
			}
		})
	}
}

func TestChangelogSamePackageNames(t *testing.T) {
	file := "//stability:spec v0.1\n\npackage P\n\n// Contract:\n// - Stability: stable\n" + spelled + "func F() {}\n"
	comparison := compare(t, history{[]string{"v1.4.0"}, map[string]string{"m.go": "package m\n"},
		map[string]string{"a/a.go": strings.Replace(file, "P", "a", 1), "b/b.go": strings.Replace(file, "P", "b", 1)}}, "")
	for text, want := range map[string]int{"`F`": 2, "`a.F`": 1, "`a.F` `example.com/m/b.F`": 0} {
		got := comparison.CheckChangelog([]byte("## Unreleased\n"+text), changelogDate).Entries
		if got != want {
			t.Errorf("%s leaves %d entries, want %d", text, got, want)
		}
	}
}

func TestChangelogEntries(t *testing.T) {
	const level = `"stability": "stable", "since": "v0.1.0 (2026-01-02)"`
	comparison := compare(t, history{[]string{"v1.4.0"},
		map[string]string{contractsFile: contracts(`{"kind": "text", "name": "m", ` + level + `, "members": {"a ` + "`b`" + ` \"c\"\n": "inherit"}}`)},
		map[string]string{contractsFile: contracts(`{"kind": "text", "name": "m", ` + level + `, "members": {"new": "inherit"}},` +
			`{"kind": "env", "name": "HOME", ` + level + `},` +
			`{"kind": "command", "name": "tool", "description": "tool.json", ` + level + `, "members": {"--dir": "inherit"}}`),
			"tool.json": `{"spec_version": "v0.1", "command": {"name": "tool", "flags": [{"name": "--dir"}]}}`}}, "")
	check := comparison.CheckChangelog(nil, changelogDate)
	want := "# Changelog\n\n## Unreleased\n\n### Added\n\n- `HOME` (stable) - added\n- `tool` (stable) - added\n\n### Changed\n\n" +
		"- `` a `b` \"c\"\\n `` (stable) - breaking: the text was reworded or removed\n"
	if string(check.Content) != want {
		t.Errorf("got:\n%s\nwant:\n%s", check.Content, want)
	}
	if again := comparison.CheckChangelog(check.Content, changelogDate); again.Entries > 0 {
		t.Errorf("the draft leaves %v", again.Problems)
	}
}

func TestChangelogCommand(t *testing.T) {
	dir := writeHistory(t, history{[]string{"v1.4.0"}, map[string]string{"m.go": changelogBefore}, map[string]string{"m.go": changelogAfter}})
	path := filepath.Join(string(dir), "CHANGELOG.md")
	got := run(t, dir, "changelog")
	if got.ExitCode != cliutil.ExitKnownRuntimeError || !strings.Contains(got.Stdout, "/CHANGELOG.md: m.Gone: ") {
		t.Errorf("got %d: %s", got.ExitCode, got.Stdout)
	}
	_, err := os.Stat(path)
	if err == nil {
		t.Error("changelog wrote a file without --write")
	}
	got = run(t, dir, "changelog", "--write")
	if got.ExitCode != 0 || !strings.Contains(got.Stdout, "added 4 entries to ") {
		t.Errorf("got %d: %s", got.ExitCode, got.Stdout)
	}
	got = run(t, dir, "changelog")
	if got.ExitCode != 0 || got.Stdout != "ok: the changelog names every change\n" {
		t.Errorf("got %d: %s", got.ExitCode, got.Stdout)
	}
	got = run(t, dir, "changelog", "--release", "v1.5.0")
	if got.ExitCode != cliutil.ExitKnownRuntimeError || !strings.Contains(got.Stdout, "rename ## Unreleased to ## v1.5.0") {
		t.Errorf("got %d: %s", got.ExitCode, got.Stdout)
	}
}
