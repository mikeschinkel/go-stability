package test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-cliutil/cliutiltest"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/cmd/go-stability/gostability"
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
		Config:      gostability.LoadConfig,
		Options:     gostability.NewOptions,
		AppInfo:     gostability.AppInfo(),
	})
}

func TestCheckCommand(t *testing.T) {
	const plain = "package m\n\nfunc F() {}\n"
	good := writeModule(t, map[string]string{"m.go": "package m\n\n" + block + "func F() {}\n"})
	bad := writeModule(t, map[string]string{"m.go": contract("Stability: solid")})
	bare := writeModule(t, map[string]string{"m.go": plain})
	configured := writeModule(t, map[string]string{"m.go": plain, ".go-stability/config.json": `{"require": ["./..."]}`})
	missing := "/m.go:3: F: exported func has no contract (missing-contract)\n"
	tests := []struct {
		name   string
		dir    dt.DirPath
		words  []string
		exit   int
		stdout string
	}{
		{"Good", good, []string{"check", "--require", "./..."}, 0, "ok: 1 of 1 exported symbols have a contract\n"},
		{"BadPrintsFileAndLine", bad, []string{"check"}, cliutil.ExitKnownRuntimeError, "/m.go:5: F: Since is required (missing-field)\n"},
		{"BadPrintsWhenQuiet", bad, []string{"check", "--quiet"}, cliutil.ExitKnownRuntimeError, "/m.go:5: F: Since is required (missing-field)\n"},
		{"ContractsAreOptional", bare, []string{"check"}, 0, "ok: 0 of 1 exported symbols have a contract\n"},
		{"RequireFlag", bare, []string{"check", "--require", "./..."}, cliutil.ExitKnownRuntimeError, missing},
		{"RequireInConfig", configured, []string{"check"}, cliutil.ExitKnownRuntimeError, missing},
		{"RequireMatchesNothing", bare, []string{"check", "--require", "./nope"}, cliutil.ExitKnownRuntimeError, ""},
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
	got := run(t, writeModule(t, map[string]string{"m.go": "package m\n\n" + block + "func F() {}\n"}), "index")
	want := `{
  "version": 1,
  "spec_version": "` + stability.SpecVersion + `",
  "module": "example.com/m",
  "packages": [
    {
      "import_path": "example.com/m",
      "name": "m",
      "dir": ".",
      "symbols": [
        {
          "name": "F",
          "kind": "func",
          "file": "m.go",
          "line": 6,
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

func TestHelpCommand(t *testing.T) {
	for _, words := range [][]string{{"help"}, {"help", "check"}} {
		got := run(t, writeModule(t, nil), words...)
		if got.ExitCode != 0 || !strings.Contains(got.Stdout, "check") {
			t.Errorf("%v: exit %d, stdout = %q", words, got.ExitCode, got.Stdout)
		}
	}
}

func TestInvalidConfig(t *testing.T) {
	got := run(t, writeModule(t, map[string]string{".go-stability/config.json": `{"require": [""]}`}), "check")
	if got.ExitCode != cliutil.ExitConfigLoadError {
		t.Errorf("exit = %d, want %d; err: %v", got.ExitCode, cliutil.ExitConfigLoadError, got.Err)
	}
}
