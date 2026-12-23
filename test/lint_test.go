// Package test holds the module's tests, which use only its exported API.
package test

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/stability"
)

// writeModule writes a module named example.com/m and returns its root. The
// keys of files are slash-separated paths.
func writeModule(t *testing.T, files map[string]string) dt.DirPath {
	t.Helper()
	dir := t.TempDir()
	write := func(name, text string) {
		path := filepath.Join(dir, filepath.FromSlash(name))
		err := os.MkdirAll(filepath.Dir(path), 0o755)
		if err != nil {
			t.Fatal(err)
		}
		err = os.WriteFile(path, []byte(text), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/m\n\ngo 1.27.0\n")
	for name, text := range files {
		write(name, text)
	}
	return dt.DirPath(dir)
}

func load(t *testing.T, files map[string]string) *stability.Index {
	t.Helper()
	index, err := stability.Load(stability.LoadArgs{Dir: writeModule(t, files)})
	if err != nil {
		t.Fatal(err)
	}
	return index
}

func lint(t *testing.T, index *stability.Index, require ...string) []string {
	t.Helper()
	problems, err := index.Lint(stability.LintArgs{Require: require})
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, p := range problems {
		got = append(got, p.String())
	}
	return got
}

func assertLines(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got:\n  %s\nwant:\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

// contract is a function named F under a contract with these field lines. The
// Contract: line is line 7 of the file and the first field is line 8.
func contract(fields ...string) string {
	var sb strings.Builder
	sb.WriteString("//stability:spec v0.1\n\npackage m\n\n// F does it.\n//\n// Contract:\n")
	for _, f := range fields {
		sb.WriteString("// - " + f + "\n")
	}
	sb.WriteString("func F() {}\n")
	return sb.String()
}

func TestValidContracts(t *testing.T) {
	deprecated := func(from, removeAfter string) []string {
		return []string{
			"Stability: deprecated",
			"Since: v1.0.0 (2023-01-10)",
			"Deprecated: v1.7.0 (2024-01-01)",
			"DeprecatedFrom: " + from,
			"RemoveAfter: " + removeAfter,
			"UseInstead: G",
		}
	}
	tests := []struct {
		name   string
		level  stability.Level
		fields []string
	}{
		{"Stable", stability.Stable, []string{"Stability: stable", "Since: v1.0.0 (2023-01-10)"}},
		{"Provisional", stability.Provisional, []string{"Stability: provisional", "Since: v1.0.0 (2023-01-10)"}},
		{"Experimental", stability.Experimental, []string{"Stability: experimental", "Since: v0.1.0 (2023-01-10)"}},
		{"Internal", stability.Internal, []string{"Stability: internal", "Since: v1.0.0 (2023-01-10)"}},
		{"Obsolete", stability.Obsolete, []string{"Stability: obsolete", "Since: v1.0.0 (2023-01-10)", "UseInstead: G"}},
		{"DeprecatedFromStable18Months", stability.Deprecated, deprecated("stable", "2025-07-01")},
		{"DeprecatedFromObsolete18Months", stability.Deprecated, deprecated("obsolete", "2025-07-01")},
		{"DeprecatedFromProvisional6Months", stability.Deprecated, deprecated("provisional", "2024-07-01")},
		{"DeprecatedFromExperimentalSameDay", stability.Deprecated, deprecated("experimental", "2024-01-01")},
		{"DeprecatedFromInternalSameDay", stability.Deprecated, deprecated("internal", "2024-01-01")},
		{"RemoveVersion", stability.Deprecated, append(deprecated("stable", "2025-07-01"), "RemoveVersion: v2.0.0")},
		{"NoteMayHoldSlashes", stability.Stable, []string{"Stability: stable", "Since: v1.0.0 (2023-01-10)", "Note: See https://example.com // and more"}},
	}
	seen := map[stability.Level]bool{}
	for _, tt := range tests {
		seen[tt.level] = true
		t.Run(tt.name, func(t *testing.T) {
			index := load(t, map[string]string{"m.go": contract(tt.fields...)})
			assertLines(t, lint(t, index, "./..."), []string{})
			c := index.Packages[0].Symbols[0].Contract
			if c == nil || c.Stability != tt.level {
				t.Fatalf("contract = %+v, want level %s", c, tt.level)
			}
		})
	}
	for _, level := range stability.Levels() {
		if !seen[level] {
			t.Errorf("no test covers level %s", level)
		}
	}
}

func TestProblems(t *testing.T) {
	const since = "Since: v1.0.0 (2023-01-10)"
	tests := []struct {
		name    string
		kind    stability.ProblemKind
		src     string
		require string
		want    []string
	}{
		{
			name: "TextAfterContract", kind: stability.MalformedContract,
			src:  "//stability:spec v0.1\n\npackage m\n\n// Contract: do not call twice.\nfunc F() {}\n",
			want: []string{`m.go:5: F: only "inherit" may follow Contract: on its line (malformed-contract)`},
		},
		{
			name: "LowercaseContract", kind: stability.MalformedContract,
			src:  "//stability:spec v0.1\n\npackage m\n\n// contract:\n// - Stability: stable\n// - " + since + "\nfunc F() {}\n",
			want: []string{`m.go:5: F: write the first line as "// Contract:" (malformed-contract)`},
		},
		{
			name: "NoSpaceBeforeContract", kind: stability.MalformedContract,
			src:  "//stability:spec v0.1\n\npackage m\n\n//Contract:\n// - Stability: stable\n// - " + since + "\nfunc F() {}\n",
			want: []string{`m.go:5: F: write the first line as "// Contract:" (malformed-contract)`},
		},
		{
			name: "BlockComment", kind: stability.MalformedContract,
			src:  "//stability:spec v0.1\n\npackage m\n\n/*\nContract:\n- Stability: stable\n*/\nfunc F() {}\n",
			want: []string{`m.go:5: F: write the contract in // comments, not /* */ (malformed-contract)`},
		},
		{
			name: "LineThatIsNotAField", kind: stability.MalformedContract,
			src:  "//stability:spec v0.1\n\npackage m\n\n// Contract:\n// - Stability: stable\n// - " + since + "\n// Stability can change.\nfunc F() {}\n",
			want: []string{`m.go:8: F: expected "// - Field: value" or a blank // line to end the contract (malformed-contract)`},
		},
		{
			name: "FieldWithNoValue", kind: stability.MalformedContract,
			src:  contract("Stability: stable", "Since:"),
			want: []string{`m.go:9: F: Since has no value (malformed-contract)`},
		},
		{
			name: "FieldAfterBlankLine", kind: stability.MalformedContract,
			src:  "//stability:spec v0.1\n\npackage m\n\n// Contract:\n// - Stability: stable\n// - " + since + "\n//\n// - Note: Lost\nfunc F() {}\n",
			want: []string{`m.go:9: F: Note is outside the contract; fields must directly follow the // Contract: line (malformed-contract)`},
		},
		{
			name: "TwoContracts", kind: stability.DuplicateContract,
			src:  "//stability:spec v0.1\n\npackage m\n\n// Contract:\n// - Stability: stable\n// - " + since + "\n//\n// Contract:\nfunc F() {}\n",
			want: []string{`m.go:9: F: a symbol can have only one contract (duplicate-contract)`},
		},
		{
			name: "BlankLineBeforeDeclaration", kind: stability.UnattachedContract,
			src: "//stability:spec v0.1\n\npackage m\n\n// Contract:\n// - Stability: stable\n// - " + since + "\n\nfunc F() {}\n",
			want: []string{
				`m.go:5: contract is not in the doc comment directly above an exported symbol (unattached-contract)`,
				`m.go:9: F: exported func has no contract (missing-contract)`,
			},
		},
		{
			name: "UnexportedSymbol", kind: stability.UnattachedContract,
			src:  "//stability:spec v0.1\n\npackage m\n\n// Contract:\n// - Stability: internal\n// - " + since + "\nfunc f() {}\n",
			want: []string{`m.go:5: contract is not in the doc comment directly above an exported symbol (unattached-contract)`},
		},
		{
			name: "FieldOfContractedStruct", kind: stability.MissingContract,
			src:  "//stability:spec v0.1\n\npackage m\n\n// Contract:\n// - Stability: stable\n// - " + since + "\ntype T struct {\n\tA int\n\tb int\n}\n",
			want: []string{`m.go:9: T.A: needs its own contract or // Contract: inherit, because T has a contract (missing-contract)`},
		},
		{
			name: "RequiredPackageReportsEachSymbolOnce", kind: stability.MissingContract, require: "./...",
			src: "//stability:spec v0.1\n\npackage m\n\n// Contract:\n// - Stability: stable\n// - " + since + "\ntype T struct{ A int }\n\nfunc F() {}\n",
			want: []string{
				`m.go:8: T.A: needs its own contract or // Contract: inherit, because T has a contract (missing-contract)`,
				`m.go:10: F: exported func has no contract (missing-contract)`,
			},
		},
		{
			name: "FunctionCannotInherit", kind: stability.NothingToInherit, require: "./...",
			src:  "//stability:spec v0.1\n\npackage m\n\n// Contract: inherit\nfunc F() {}\n",
			want: []string{`m.go:5: F: nothing to inherit; only struct fields, interface methods and members of a const, var or type group can inherit (nothing-to-inherit)`},
		},
		{
			name: "ParentHasNoContract", kind: stability.NothingToInherit,
			src: "//stability:spec v0.1\n\npackage m\n\ntype T struct {\n\t// Contract: inherit\n\tA int\n}\n",
			want: []string{
				`m.go:5: T: exported type has no contract (missing-contract)`,
				`m.go:6: T.A: nothing to inherit; T has no contract (nothing-to-inherit)`,
			},
		},
		{
			name: "UnknownField", kind: stability.UnknownField,
			src:  contract("Stability: stable", since, "Replacement: G"),
			want: []string{`m.go:10: F: unknown field Replacement (unknown-field)`},
		},
		{
			name: "FieldInWrongCase", kind: stability.UnknownField,
			src:  contract("Stability: stable", since, "note: x"),
			want: []string{`m.go:10: F: unknown field note; did you mean Note? (unknown-field)`},
		},
		{
			name: "DuplicateField", kind: stability.DuplicateField,
			src:  contract("Stability: stable", since, since),
			want: []string{`m.go:10: F: Since is given twice (duplicate-field)`},
		},
		{
			name: "EmptyContract", kind: stability.MissingField,
			src: contract(),
			want: []string{
				`m.go:7: F: Stability is required (missing-field)`,
				`m.go:7: F: Since is required (missing-field)`,
			},
		},
		{
			name: "DeprecatedNeedsFourMore", kind: stability.MissingField,
			src: contract("Stability: deprecated", since),
			want: []string{
				`m.go:7: F: Deprecated is required for a deprecated symbol (missing-field)`,
				`m.go:7: F: DeprecatedFrom is required for a deprecated symbol (missing-field)`,
				`m.go:7: F: RemoveAfter is required for a deprecated symbol (missing-field)`,
				`m.go:7: F: UseInstead is required for a deprecated symbol (missing-field)`,
			},
		},
		{
			name: "ObsoleteNeedsUseInstead", kind: stability.MissingField,
			src:  contract("Stability: obsolete", since),
			want: []string{`m.go:7: F: UseInstead is required for an obsolete symbol (missing-field)`},
		},
		{
			name: "RemovalFieldsOnStable", kind: stability.FieldNotAllowed,
			src: contract("Stability: stable", since, "RemoveAfter: 2030-01-01", "RemoveVersion: v2.0.0"),
			want: []string{
				`m.go:10: F: RemoveAfter is only for deprecated symbols, and this one is stable (field-not-allowed)`,
				`m.go:11: F: RemoveVersion is only for deprecated symbols, and this one is stable (field-not-allowed)`,
			},
		},
		{
			name: "TrailingComment", kind: stability.TrailingComment,
			src:  contract("Stability: stable // for now", since),
			want: []string{`m.go:8: F: a // comment can't follow Stability's value; use a Note field (trailing-comment)`},
		},
		{
			name: "UnknownLevel", kind: stability.UnknownLevel,
			src:  contract("Stability: Stable", since),
			want: []string{`m.go:8: F: unknown level "Stable" in Stability; use one of stable, provisional, experimental, obsolete, deprecated, internal (unknown-level)`},
		},
		{
			name: "DeprecatedFromDeprecated", kind: stability.UnknownLevel,
			src: contract("Stability: deprecated", since, "Deprecated: v1.7.0 (2024-01-01)", "DeprecatedFrom: deprecated",
				"RemoveAfter: 2025-07-01", "UseInstead: G"),
			want: []string{`m.go:11: F: DeprecatedFrom is the level before the symbol was deprecated, so it can't be deprecated (unknown-level)`},
		},
		{
			name: "SinceWithoutDate", kind: stability.BadVersion,
			src:  contract("Stability: stable", "Since: v1.0.0"),
			want: []string{`m.go:9: F: Since "v1.0.0" must be written vX.Y.Z (YYYY-MM-DD) (bad-version)`},
		},
		{
			name: "RemoveVersionIncomplete", kind: stability.BadVersion,
			src: contract("Stability: deprecated", since, "Deprecated: v1.7.0 (2024-01-01)", "DeprecatedFrom: stable",
				"RemoveAfter: 2025-07-01", "UseInstead: G", "RemoveVersion: v2"),
			want: []string{`m.go:14: F: RemoveVersion "v2" must be written vX.Y.Z (bad-version)`},
		},
		{
			name: "DateThatDoesNotExist", kind: stability.BadDate,
			src:  contract("Stability: stable", "Since: v1.0.0 (2023-02-30)"),
			want: []string{`m.go:9: F: Since "v1.0.0 (2023-02-30)" needs a real date written YYYY-MM-DD (bad-date)`},
		},
		{
			name: "RemoveAfterNotADate", kind: stability.BadDate,
			src: contract("Stability: deprecated", since, "Deprecated: v1.7.0 (2024-01-01)", "DeprecatedFrom: stable",
				"RemoveAfter: July 2025", "UseInstead: G"),
			want: []string{`m.go:12: F: RemoveAfter "July 2025" must be a real date written YYYY-MM-DD (bad-date)`},
		},
		{
			name: "DeprecatedBeforeSince", kind: stability.WrongOrder,
			src: contract("Stability: deprecated", since, "Deprecated: v0.9.0 (2022-01-01)", "DeprecatedFrom: experimental",
				"RemoveAfter: 2025-07-01", "UseInstead: G"),
			want: []string{`m.go:10: F: Deprecated v0.9.0 (2022-01-01) is earlier than Since v1.0.0 (2023-01-10) (wrong-order)`},
		},
		{
			name: "RemovedBeforeDeprecated", kind: stability.WrongOrder,
			src: contract("Stability: deprecated", since, "Deprecated: v1.7.0 (2024-01-01)", "DeprecatedFrom: stable",
				"RemoveAfter: 2023-12-31", "UseInstead: G", "RemoveVersion: v1.7.0"),
			want: []string{
				`m.go:12: F: RemoveAfter 2023-12-31 is earlier than the Deprecated date 2024-01-01 (wrong-order)`,
				`m.go:14: F: RemoveVersion v1.7.0 must be later than the Deprecated version v1.7.0 (wrong-order)`,
			},
		},
		{
			name: "StableNeeds18Months", kind: stability.NoticeTooShort,
			src: contract("Stability: deprecated", since, "Deprecated: v1.7.0 (2024-01-01)", "DeprecatedFrom: stable",
				"RemoveAfter: 2025-06-30", "UseInstead: G"),
			want: []string{`m.go:12: F: RemoveAfter 2025-06-30 is too soon; a symbol deprecated from stable on 2024-01-01 must stay until 2025-07-01 (notice-too-short)`},
		},
		{
			name: "ObsoleteNeeds18Months", kind: stability.NoticeTooShort,
			src: contract("Stability: deprecated", since, "Deprecated: v1.7.0 (2024-01-01)", "DeprecatedFrom: obsolete",
				"RemoveAfter: 2025-06-30", "UseInstead: G"),
			want: []string{`m.go:12: F: RemoveAfter 2025-06-30 is too soon; a symbol deprecated from obsolete on 2024-01-01 must stay until 2025-07-01 (notice-too-short)`},
		},
		{
			name: "ProvisionalNeeds6Months", kind: stability.NoticeTooShort,
			src: contract("Stability: deprecated", since, "Deprecated: v1.7.0 (2024-08-31)", "DeprecatedFrom: provisional",
				"RemoveAfter: 2025-02-27", "UseInstead: G"),
			want: []string{`m.go:12: F: RemoveAfter 2025-02-27 is too soon; a symbol deprecated from provisional on 2024-08-31 must stay until 2025-02-28 (notice-too-short)`},
		},
		{
			name: "NoSpecVersion", kind: stability.MissingSpecVersion,
			src:  "package m\n\nvar g int\n\n" + block + "func F() {}\n",
			want: []string{`m.go:5: a file with a contract needs a //stability:spec v0.1 line above its package line (missing-spec-version)`},
		},
		{
			name: "UnknownSpecVersion", kind: stability.BadSpecVersion,
			src:  "//stability:spec v9.9\n\npackage m\n\n" + block + "func F() {}\n",
			want: []string{`m.go:1: unknown spec version "v9.9"; this tool reads v0.1 (bad-spec-version)`},
		},
		{
			name: "SpecVersionWithPatch", kind: stability.BadSpecVersion,
			src:  "//stability:spec v0.1.0\n\npackage m\n\n" + block + "func F() {}\n",
			want: []string{`m.go:1: unknown spec version "v0.1.0"; this tool reads v0.1 (bad-spec-version)`},
		},
		{
			name: "SpecVersionLeftOut", kind: stability.BadSpecVersion,
			src:  "//stability:spec\n\npackage m\n",
			want: []string{`m.go:1: unknown spec version ""; this tool reads v0.1 (bad-spec-version)`},
		},
		{
			name: "SpecLineWithSpace", kind: stability.BadDirective,
			src:  "// stability:spec v0.1\n\npackage m\n\n" + block + "func F() {}\n",
			want: []string{`m.go:1: write the line as //stability:spec, with no space after // (bad-directive)`},
		},
		{
			name: "SpecLineBelowPackage", kind: stability.BadDirective,
			src:  "package m\n\n//stability:spec v0.1\n\n" + block + "func F() {}\n",
			want: []string{`m.go:3: //stability:spec must be above the package line (bad-directive)`},
		},
		{
			name: "TwoSpecLines", kind: stability.BadDirective,
			src:  "//stability:spec v0.1\n//stability:spec v0.1\n\npackage m\n\n" + block + "func F() {}\n",
			want: []string{`m.go:2: a file can have only one //stability: line (bad-directive)`},
		},
		{
			name: "UnknownDirective", kind: stability.BadDirective,
			src:  "//stability:n/a\n\npackage m\n",
			want: []string{`m.go:1: unknown directive //stability:n/a; use //stability:spec or //stability:none (bad-directive)`},
		},
		{
			name: "NoneAndSpec", kind: stability.BadDirective,
			src:  "//stability:none\n//stability:spec v0.1\n\npackage m\n",
			want: []string{`m.go:2: a file can have only one //stability: line (bad-directive)`},
		},
		{
			name: "NoneWithContract", kind: stability.UnexpectedContract,
			src:  "//stability:none\n\npackage m\n\n" + block + "func F() {}\n",
			want: []string{`m.go:5: the file is marked //stability:none, so it can't have a contract (unexpected-contract)`},
		},
		{
			name: "FieldMoreStableThanType", kind: stability.MoreStableThanParent,
			src:  "//stability:spec v0.1\n\npackage m\n\n" + block + "type T struct {\n\t// Contract:\n\t// - Stability: stable\n\t// - " + since + "\n\tA int\n}\n",
			want: []string{`m.go:12: T.A: stable promises more than T, which is experimental (more-stable-than-parent)`},
		},
		{
			name: "MethodMoreStableThanType", kind: stability.MoreStableThanParent,
			src:  "//stability:spec v0.1\n\npackage m\n\n" + block + "type T int\n\n// Contract:\n// - Stability: provisional\n// - " + since + "\nfunc (T) M() {}\n",
			want: []string{`m.go:13: T.M: provisional promises more than T, which is experimental (more-stable-than-parent)`},
		},
		{
			name: "FileWithoutContracts", kind: stability.UncontractedFile,
			src:  "package m\n\nfunc F() {}\n\nfunc G() {}\n",
			want: []string{`m.go:3: file exports 2 symbols and has no contracts; add them, or put //stability:none above its package line (uncontracted-file)`},
		},
	}
	seen := map[stability.ProblemKind]bool{}
	for _, tt := range tests {
		seen[tt.kind] = true
		t.Run(tt.name, func(t *testing.T) {
			index := load(t, map[string]string{"m.go": tt.src})
			var require []string
			if tt.require != "" {
				require = append(require, tt.require)
			}
			assertLines(t, lint(t, index, require...), tt.want)
			if !strings.Contains(strings.Join(tt.want, "\n"), "("+string(tt.kind)+")") {
				t.Errorf("the case does not produce %s", tt.kind)
			}
		})
	}
	for _, tt := range contractsFileCases {
		seen[tt.kind] = true
	}
	seen[stability.BadDescription] = true // See commands_test.go.
	for _, kind := range warningKinds {
		seen[kind] = true
	}
	for _, kind := range stability.ProblemKinds() {
		if !seen[kind] {
			t.Errorf("no test covers problem %s", kind)
		}
	}
}

func TestNoneNeedsNoContracts(t *testing.T) {
	index := load(t, map[string]string{
		"a.go": "//stability:none generated code\n\npackage m\n\nfunc A() {}\n",
		"b.go": "package m\n\nvar unexported int\n",
	})
	assertLines(t, lint(t, index), []string{})
	file := index.Packages[0].Files[0]
	if !file.NoContracts || file.Reason != "generated code" {
		t.Errorf("file = %+v, want it marked with its reason", file)
	}
}

func TestSupportedSpecVersions(t *testing.T) {
	tests := []struct {
		name            string
		published, want []stability.SpecVersion
	}{
		{"None", nil, nil},
		{"FewerThanThree", []stability.SpecVersion{"v0.1", "v0.2"}, []stability.SpecVersion{"v0.1", "v0.2"}},
		{"DropsTheOldest", []stability.SpecVersion{"v0.1", "v0.2", "v0.3", "v0.4"}, []stability.SpecVersion{"v0.2", "v0.3", "v0.4"}},
		{"FirstMajor", []stability.SpecVersion{"v0.7", "v0.8", "v0.9", "v1.0"}, []stability.SpecVersion{"v0.8", "v0.9", "v1.0"}},
		{"MinorsShareAMajor", []stability.SpecVersion{"v0.9", "v1.0", "v1.1", "v2.0", "v3.0", "v3.1"}, []stability.SpecVersion{"v1.0", "v1.1", "v2.0", "v3.0", "v3.1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stability.SupportedSpecVersions(tt.published)
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStatus(t *testing.T) {
	index := load(t, map[string]string{
		"a.go":            contract("Stability: stable", "Since: v1.0.0 (2023-01-10)") + "\nfunc A() {}\n",
		"b.go":            "//stability:none\n\npackage m\n\nfunc B() {}\n",
		"c.go":            "package m\n\nfunc C() {}\n",
		"d.go":            "package m\n",
		"internal/x/x.go": "package x\n\nfunc X() {}\n",
	})
	got, err := index.Status(stability.StatusArgs{})
	if err != nil {
		t.Fatal(err)
	}
	want := stability.Status{
		Files: stability.FileStatus{
			Total: 3, SpecVersions: map[stability.SpecVersion]int{stability.SpecV0_1: 1}, NoContracts: 1, Undecided: 1,
		},
		Symbols: stability.SymbolStatus{
			Total: 4, Levels: map[stability.Level]int{stability.Stable: 1}, NoContracts: 1, Missing: 2,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
