package test

import (
	"errors"
	"strconv"
	"testing"

	"github.com/mikeschinkel/go-stability/stability"
)

// warningKinds are the kinds that TestLintProblems doesn't cover.
var warningKinds = []stability.ProblemKind{
	stability.UnreadValue, stability.RemovalDue,
	// These are in compare_test.go.
	stability.RemovedWithoutNotice, stability.RemovedTooSoon, stability.ReleaseTooSmall,
	stability.PromiseLowered, stability.NoticeChanged, stability.ProtocolBroken,
	// These are in changelog_test.go.
	stability.MissingEntry, stability.WrongHeading,
}

func lintArgs(t *testing.T, index *stability.Index, args stability.LintArgs) []string {
	t.Helper()
	problems, err := index.Lint(args)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, p := range problems {
		got = append(got, p.String())
	}
	return got
}

func noContract(where, what string) string {
	return where + ": " + what + ": has no contract in .go-stability/contracts.json (missing-contract)"
}

const unreadText = `: warning: this text is built at run time, so it can't have a contract; use a template, such as Printf's format (unread-value)`

func TestCoverText(t *testing.T) {
	files := map[string]string{
		"a.go": `//stability:none

package m

import (
	"errors"
	f "fmt"
	"log"
	"os"
	"text/template"
	"time"
)

var err1 = errors.New("plain")
var err2 = errors.New("one " + ("and " + two))
var err3 = errors.New(f.Sprintf("bad %s", "x"))

func print(s string, l *log.Logger) {
	f.Fprintf(os.Stderr, "to %s\n", s)
	f.Println("plain", "second", s)
	f.Println()
	f.Println("\n")
	f.Println(s)
	f.Println("got " + s)
	_ = f.Sprintf("only a value")
	l.Printf("method")
	template.Must(template.New("t").Parse("Hi {{.}}"))
	time.Parse("layout", s)
	say("own")
}
`,
		"b.go": "package m\n\nconst two = \"two\"\n\nfunc say(string) {}\n",
		"c.go": "//stability:none\n\npackage m\n\ntype fmt struct{}\n\nfunc g(x fmt) { x.Println(\"not a package\") }\n",
	}
	index, err := stability.Load(stability.LoadArgs{
		Dir: writeModule(t, files), TextFunctions: []string{".Printf", "example.com/m.say"},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertLines(t, lintArgs(t, index, stability.LintArgs{}), []string{})
	assertLines(t, lintArgs(t, index, stability.LintArgs{Cover: []stability.ContractKind{stability.TextContract}}), []string{
		noContract("a.go:14", `text "plain"`),
		noContract("a.go:15", `text "one and two"`),
		noContract("a.go:16", `text "bad %s"`),
		noContract("a.go:19", `text "to %s\n"`),
		noContract("a.go:20", `text "second"`),
		"a.go:23" + unreadText,
		"a.go:24" + unreadText,
		noContract("a.go:26", `text "method"`),
		noContract("a.go:27", `text "Hi {{.}}"`),
		noContract("a.go:29", `text "own"`),
	})
}

func TestCoverComparesContracts(t *testing.T) {
	index := load(t, map[string]string{
		"m.go": `//stability:none

package m

import (
	"errors"
	"os"
)

var err1 = errors.New("kept")
var err2 = errors.New("reworded now")
var a, b = os.Getenv("KEPT"), os.Getenv("NEW")

func c(name string) string { return os.Getenv(name) }
`,
		contractsFile: contracts(`{"kind": "text", "name": "errors", ` + jsonLevel + `, "members": {"kept": "inherit",
"reworded": "inherit"}},
{"kind": "env", "name": "KEPT", ` + jsonLevel + `}`),
	})
	assertLines(t, lintArgs(t, index, stability.LintArgs{Cover: stability.ContractKinds()}), []string{
		`.go-stability/contracts.json:1: the module covers format, but the file has no format contract (missing-contract)`,
		`.go-stability/contracts.json:1: the module covers command, but the file has no command contract (missing-contract)`,
		`.go-stability/contracts.json:1: the module covers protocol, but the file has no protocol contract (missing-contract)`,
		`.go-stability/contracts.json:5: text errors reworded: no such text in the source (unknown-member)`,
		noContract("m.go:11", `text "reworded now"`),
		noContract("m.go:12", `env "NEW"`),
		`m.go:14: warning: this environment variable's name is built at run time, so lint can't tell whether it has a contract (unread-value)`,
	})
}

func TestImportNames(t *testing.T) {
	for path, name := range map[string]string{
		"example.com/term": "term", "example.com/go-term": "term", "example.com/term-go": "term", "example.com/go-term/v2": "term",
	} {
		src := "//stability:none\n\npackage m\n\nimport " + strconv.Quote(path) + "\n\nfunc f() { " + name + ".Say(\"hi\") }\n"
		index, err := stability.Load(stability.LoadArgs{
			Dir: writeModule(t, map[string]string{"m.go": src}), TextFunctions: []string{path + ".Say"},
		})
		if err != nil {
			t.Fatal(err)
		}
		got := lintArgs(t, index, stability.LintArgs{Cover: []stability.ContractKind{stability.TextContract}})
		assertLines(t, got, []string{noContract("m.go:7", `text "hi"`)})
	}
}

func TestCoverErrors(t *testing.T) {
	index := load(t, map[string]string{"m.go": "package m\n"})
	_, err := index.Lint(stability.LintArgs{Cover: []stability.ContractKind{"words"}})
	if !errors.Is(err, stability.ErrInvalidCover) {
		t.Errorf("err = %v, want ErrInvalidCover", err)
	}
	for _, function := range []string{"Printf", "example.com/term.", "example.com/.Say", ""} {
		_, err := stability.Load(stability.LoadArgs{Dir: writeModule(t, nil), TextFunctions: []string{function}})
		if !errors.Is(err, stability.ErrInvalidTextFunction) {
			t.Errorf("%q: err = %v, want ErrInvalidTextFunction", function, err)
		}
	}
}

func TestRemovalDue(t *testing.T) {
	const deprecated = `"stability": "deprecated", "since": "v1.0.0 (2023-01-10)", "deprecated": "v1.7.0 (2024-01-01)", ` +
		`"deprecated_from": "stable", "remove_after": "2025-07-01", "use_instead": "NEW"`
	index := load(t, map[string]string{
		"m.go": contract("Stability: deprecated", "Since: v1.0.0 (2023-01-10)", "Deprecated: v1.7.0 (2024-01-01)",
			"DeprecatedFrom: stable", "RemoveAfter: 2025-07-01", "UseInstead: G"),
		contractsFile: contracts(`{"kind": "env", "name": "OLD", ` + deprecated + `}`),
	})
	assertLines(t, lintArgs(t, index, stability.LintArgs{}), []string{})
	assertLines(t, lintArgs(t, index, stability.LintArgs{Today: "2025-07-01"}), []string{})
	assertLines(t, lintArgs(t, index, stability.LintArgs{Today: "2025-07-02"}), []string{
		`.go-stability/contracts.json:4: warning: env OLD: deprecated, and its removal date 2025-07-01 has passed (removal-due)`,
		`m.go:14: warning: F: deprecated, and its removal date 2025-07-01 has passed (removal-due)`,
	})
	problems, err := index.Lint(stability.LintArgs{Today: "2025-07-02"})
	if err != nil || stability.CountErrors(problems) != 0 {
		t.Errorf("errors = %d, err = %v; want only warnings", stability.CountErrors(problems), err)
	}
}
