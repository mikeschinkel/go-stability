package test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-cliutil/cliutiltest"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/cmd/gostab/stabcmds"
	"github.com/mikeschinkel/go-stability/stability"
)

func TestMain(m *testing.M) {
	err := cliutil.Initialize()
	if err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func run(t *testing.T, dir dt.DirPath, words ...string) cliutiltest.Result {
	t.Helper()
	return cliutiltest.Run(t, cliutiltest.Args{
		CommandLine: append(words, "--dir", string(dir)),
		Config:      stabcmds.LoadConfig,
		Options:     stabcmds.NewOptions,
		AppInfo:     stabcmds.AppInfo(),
	})
}

func TestLintCommand(t *testing.T) {
	const plain = "package m\n\nfunc F() {}\n"
	good := writeModule(t, map[string]string{"m.go": "//stability:spec v0.1\n\npackage m\n\n" + block + "func F() {}\n"})
	bad := writeModule(t, map[string]string{"m.go": contract("Stability: solid")})
	bare := writeModule(t, map[string]string{"m.go": plain})
	configured := writeModule(t, map[string]string{"m.go": plain, "sub/s.go": "package sub\n\n" + "var s int\n", ".go-stability/config.json": `{"require": ["./sub"]}`})
	missing := "/m.go:3: file exports 1 symbol and has no contracts"
	tests := []struct {
		name   string
		dir    dt.DirPath
		words  []string
		exit   int
		stdout string
	}{
		{"Good", good, []string{"lint", "--require", "./..."}, 0, "ok: no contract problems\n"},
		{"BadPrintsFileAndLine", bad, []string{"lint"}, cliutil.ExitKnownRuntimeError, "/m.go:7: F: Since is required (missing-field)\n"},
		{"BadPrintsWhenQuiet", bad, []string{"lint", "--quiet"}, cliutil.ExitKnownRuntimeError, "/m.go:7: F: Since is required (missing-field)\n"},
		{"ContractsAreRequired", bare, []string{"lint"}, cliutil.ExitKnownRuntimeError, missing},
		{"RequireFlag", bare, []string{"lint", "--require", "./..."}, cliutil.ExitKnownRuntimeError, missing},
		{"ConfigNarrows", configured, []string{"lint"}, 0, "ok: no contract problems\n"},
		{"FlagReplacesConfig", configured, []string{"lint", "--require", "./..."}, cliutil.ExitKnownRuntimeError, missing},
		{"RequireMatchesNothing", bare, []string{"lint", "--require", "./nope"}, cliutil.ExitKnownRuntimeError, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := run(t, tt.dir, tt.words...)
			if got.ExitCode != tt.exit {
				t.Errorf("exit = %d, want %d; err: %v", got.ExitCode, tt.exit, got.Err)
			}
			if !strings.Contains(got.Stdout, tt.stdout) {
				t.Errorf("stdout = %q, want it to hold %q", got.Stdout, tt.stdout)
			}
		})
	}
}

func TestIndexCommand(t *testing.T) {
	got := run(t, writeModule(t, map[string]string{"m.go": "//stability:spec v0.1\n\npackage m\n\n" + block + "func F() {}\n"}), "index")
	want := `{
  "version": 1,
  "module": "example.com/m",
  "packages": [
    {
      "import_path": "example.com/m",
      "name": "m",
      "dir": ".",
      "files": [
        {
          "path": "m.go",
          "spec_version": "v0.1"
        }
      ],
      "symbols": [
        {
          "name": "F",
          "kind": "func",
          "file": "m.go",
          "line": 8,
          "contract": {
            "stability": "experimental",
            "since": {
              "version": "v0.1.0",
              "date": "2026-01-02"
            }
          }
        }
      ]
    }
  ]
}
`
	if got.ExitCode != 0 || got.Stdout != want {
		t.Errorf("exit %d, stdout:\n%s", got.ExitCode, got.Stdout)
	}
	if got.Stderr != "" {
		t.Errorf("stderr = %q, want none", got.Stderr)
	}
}

func TestIndexWarnsAboutProblems(t *testing.T) {
	got := run(t, writeModule(t, map[string]string{"m.go": contract("Stability: solid")}), "index")
	if got.ExitCode != 0 || !strings.Contains(got.Stderr, "2 contract problems") {
		t.Errorf("exit %d, stderr = %q", got.ExitCode, got.Stderr)
	}
	if !json.Valid([]byte(got.Stdout)) {
		t.Errorf("stdout is not JSON: %s", got.Stdout)
	}
}

func TestLintJSON(t *testing.T) {
	good := writeModule(t, map[string]string{"m.go": "//stability:spec v0.1\n\npackage m\n\n" + block + "func F() {}\n"})
	got := run(t, good, "lint", "--json")
	if got.ExitCode != 0 || got.Stdout != "[]\n" {
		t.Errorf("exit %d, stdout = %q, want an empty array", got.ExitCode, got.Stdout)
	}
	got = run(t, writeModule(t, map[string]string{"m.go": "package m\n\nfunc F() {}\n"}), "lint", "--json")
	var problems []stability.Problem
	err := json.Unmarshal([]byte(got.Stdout), &problems)
	if err != nil {
		t.Fatalf("%v in %q", err, got.Stdout)
	}
	if got.ExitCode != cliutil.ExitKnownRuntimeError || len(problems) != 1 || problems[0].Kind != stability.UncontractedFile {
		t.Errorf("exit %d, problems = %+v", got.ExitCode, problems)
	}
}

func TestLintConfig(t *testing.T) {
	src := "//stability:none\n\npackage m\n\nimport \"example.com/term\"\n\nfunc F(s string) {\n\tterm.Say(\"hello\")\n\tterm.Say(s)\n}\n"
	config := `{"cover": ["text"], "text_functions": ["example.com/term.Say"]}`
	dir := writeModule(t, map[string]string{"m.go": src, ".go-stability/config.json": config})
	got := run(t, dir, "lint")
	want := string(dir) + "/m.go:8: text \"hello\": has no contract in .go-stability/contracts.json (missing-contract)\n" +
		string(dir) + "/m.go:9: warning: this text is built at run time"
	if got.ExitCode != cliutil.ExitKnownRuntimeError || !strings.HasPrefix(got.Stdout, want) {
		t.Errorf("exit %d, stdout:\n%s", got.ExitCode, got.Stdout)
	}
	// A warning alone doesn't fail.
	dir = writeModule(t, map[string]string{
		"m.go": src, ".go-stability/config.json": config,
		contractsFile: contracts(`{"kind": "text", "name": "greetings", ` + jsonLevel + `, "members": {"hello": "inherit"}}`),
	})
	got = run(t, dir, "lint")
	if got.ExitCode != 0 || !strings.Contains(got.Stdout, "warning: ") {
		t.Errorf("exit %d, stdout:\n%s", got.ExitCode, got.Stdout)
	}
	got = run(t, writeModule(t, map[string]string{".go-stability/config.json": `{"cover": ["words"]}`}), "lint")
	if got.ExitCode == 0 || !strings.Contains(got.Err.Error(), "cannot cover this kind") {
		t.Errorf("exit %d, err %v", got.ExitCode, got.Err)
	}
}

func TestStatusCommand(t *testing.T) {
	dir := writeModule(t, map[string]string{
		"a.go": contract("Stability: stable", "Since: v1.0.0 (2023-01-10)"),
		"b.go": "package m\n\nfunc B() {}\n",
	})
	want := `Files that export symbols: 2
  spec v0.1          1
  //stability:none   0
  undecided          1
Exported symbols: 2
  stable             1
  provisional        0
  experimental       0
  obsolete           0
  deprecated         0
  internal           0
  //stability:none   0
  no contract        1
`
	got := run(t, dir, "status")
	if got.ExitCode != 0 || got.Stdout != want {
		t.Errorf("exit %d, stdout:\n%s", got.ExitCode, got.Stdout)
	}
	got = run(t, dir, "status", "--json")
	var status stability.Status
	err := json.Unmarshal([]byte(got.Stdout), &status)
	if err != nil || got.ExitCode != 0 || status.Files.Total != 2 {
		t.Errorf("exit %d, err %v, stdout:\n%s", got.ExitCode, err, got.Stdout)
	}
}

func TestStatusCountsContractsFile(t *testing.T) {
	got := run(t, writeModule(t, map[string]string{
		contractsFile: contracts(`{"kind": "env", "name": "X", ` + jsonLevel + `}, {"kind": "env", "name": "Y"}`),
	}), "status")
	want := `Contracts in .go-stability/contracts.json: 2
  stable             0
  provisional        0
  experimental       1
  obsolete           0
  deprecated         0
  internal           0
  invalid            1
`
	if got.ExitCode != 0 || !strings.HasSuffix(got.Stdout, want) {
		t.Errorf("exit %d, stdout:\n%s", got.ExitCode, got.Stdout)
	}
}

func TestHelpCommand(t *testing.T) {
	for _, words := range [][]string{{"help"}, {"help", "lint"}} {
		got := run(t, writeModule(t, nil), words...)
		if got.ExitCode != 0 || !strings.Contains(got.Stdout, "lint") {
			t.Errorf("%v: exit %d, stdout = %q", words, got.ExitCode, got.Stdout)
		}
		if len(words) == 1 && !strings.Contains(got.Stdout, "Version: v") {
			t.Errorf("%v: stdout = %q, want it to show the version", words, got.Stdout)
		}
	}
}

// TestOwnContracts lints this repository's modules, which follow the spec too.
func TestOwnContracts(t *testing.T) {
	for _, dir := range []dt.DirPath{"../stability", "../cmd/gostab"} {
		got := run(t, dir, "lint")
		if got.ExitCode != 0 {
			t.Errorf("%s: exit %d, stdout = %q", dir, got.ExitCode, got.Stdout)
		}
	}
}

func TestInvalidConfig(t *testing.T) {
	got := run(t, writeModule(t, map[string]string{".go-stability/config.json": `{"require": [""]}`}), "lint")
	if got.ExitCode != cliutil.ExitConfigLoadError {
		t.Errorf("exit = %d, want %d; err: %v", got.ExitCode, cliutil.ExitConfigLoadError, got.Err)
	}
}
