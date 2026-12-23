package test

import (
	"errors"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/stability"
)

const block = "// Contract:\n// - Stability: experimental\n// - Since: v0.1.0 (2026-01-02)\n"

func TestLoadFindsEverySymbol(t *testing.T) {
	index := load(t, map[string]string{"m.go": `package m

const A, b = 1, 2

const (
	C = iota
	d
)

var V int

type (
	T[K any] struct {
		F, G int
		Embedded
		*P
		hidden
		Nested struct{ Deep int }
		List   []struct{ Item int }
	}
	Embedded struct{}
	hidden   struct{ Unseen int }
)

type P struct{}

type I interface {
	Do()
	private()
	error
}

type Alias = P

func Fn() {}
func fn() {}

func (t *T[K]) M()     {}
func (t T[K]) m()      {}
func (h hidden) Seen() {}
`})
	want := []string{
		"const A", "const C", "var V", "type T", "field T.F", "field T.G", "field T.Embedded", "field T.P",
		"field T.Nested", "field T.Nested.Deep", "field T.List", "field T.List.Item",
		"type Embedded", "type P", "type I", "interface-method I.Do", "type Alias", "func Fn", "method T.M",
	}
	got := []string{}
	for _, sym := range index.Packages[0].Symbols {
		got = append(got, string(sym.Kind)+" "+sym.Name)
	}
	assertLines(t, got, want)
}

func TestInherit(t *testing.T) {
	index := load(t, map[string]string{"m.go": "//stability:spec v0.1\n\npackage m\n\n" + block + `type T struct {
	// Contract: inherit
	A int
	// Contract:
	// - Stability: internal
	// - Since: v0.2.0 (2026-02-02)
	B struct {
		// Contract: inherit
		C int
	}
}

` + block + `const (
	// Contract: inherit
	X = iota
	// Contract: inherit
	Y
)

` + block + `type I interface {
	// Contract: inherit
	Do()
}
`})
	assertLines(t, lint(t, index, "./..."), []string{})
	want := map[string]stability.Level{
		"T.A": stability.Experimental, "T.B.C": stability.Internal, "X": stability.Experimental,
		"Y": stability.Experimental, "I.Do": stability.Experimental,
	}
	found := 0
	for _, sym := range index.Packages[0].Symbols {
		level, inherits := want[sym.Name]
		if sym.Inherited != inherits {
			t.Errorf("%s: Inherited = %v, want %v", sym.Name, sym.Inherited, inherits)
		}
		if !inherits {
			continue
		}
		found++
		if sym.Contract.Stability != level {
			t.Errorf("%s: level = %s, want %s", sym.Name, sym.Contract.Stability, level)
		}
	}
	if found != len(want) {
		t.Errorf("found %d inheriting symbols, want %d", found, len(want))
	}
}

func TestLoadChoosesFiles(t *testing.T) {
	src := func(pkg, name string) string { return "package " + pkg + "\n\nfunc " + name + "() {}\n" }
	index := load(t, map[string]string{
		"m.go":              src("m", "Root"),
		"m_windows.go":      src("m", "Windows"),
		"m_test.go":         src("m", "Test"),
		"gen.go":            "//go:build ignore\n\npackage main\n\nfunc Gen() {}\n",
		"sub/sub.go":        src("sub", "Sub"),
		"internal/x/x.go":   src("x", "X"),
		"cmd/tool/main.go":  src("main", "Main"),
		"vendor/v/v.go":     src("v", "Vendored"),
		"testdata/d.go":     src("d", "Data"),
		"_old/o.go":         src("o", "Old"),
		".hidden/h.go":      src("h", "Hidden"),
		"other/go.mod":      "module example.com/other\n",
		"other/o.go":        src("other", "Other"),
		"other/deep/dep.go": src("deep", "Deep"),
	})
	got := []string{}
	for _, pkg := range index.Packages {
		for _, sym := range pkg.Symbols {
			got = append(got, pkg.ImportPath+"."+sym.Name)
		}
	}
	assertLines(t, got, []string{
		"example.com/m.Root", "example.com/m.Windows", "example.com/m/cmd/tool.Main",
		"example.com/m/internal/x.X", "example.com/m/sub.Sub",
	})
}

func TestRequirePatterns(t *testing.T) {
	src := func(pkg string) string { return "package " + pkg + "\n\nfunc F() {}\n" }
	index := load(t, map[string]string{
		"m.go": src("m"), "a/a.go": src("a"), "a/b/b.go": src("b"), "ab/ab.go": src("ab"),
		"internal/x/x.go": src("x"), "cmd/tool/main.go": src("main"),
	})
	line := func(file string) string {
		return file + ":3: file exports 1 symbol and has no contracts; add them, or put //stability:none above its package line (uncontracted-file)"
	}
	tests := []struct {
		name     string
		patterns []string
		want     []string
	}{
		{"NoneMeansAllImportable", nil, []string{line("a/a.go"), line("a/b/b.go"), line("ab/ab.go"), line("m.go")}},
		{"Root", []string{"."}, []string{line("m.go")}},
		{"AllImportable", []string{"./..."}, []string{line("a/a.go"), line("a/b/b.go"), line("ab/ab.go"), line("m.go")}},
		{"Tree", []string{"./a/..."}, []string{line("a/a.go"), line("a/b/b.go")}},
		{"One", []string{"./a"}, []string{line("a/a.go")}},
		{"ImportPath", []string{"example.com/m/a/..."}, []string{line("a/a.go"), line("a/b/b.go")}},
		{"ModulePath", []string{"example.com/m"}, []string{line("m.go")}},
		{"OverlapCountsOnce", []string{"./a", "a/..."}, []string{line("a/a.go"), line("a/b/b.go")}},
		{"InternalByName", []string{"./internal/x"}, []string{line("internal/x/x.go")}},
		{"MainByName", []string{"./cmd/tool"}, []string{line("cmd/tool/main.go")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertLines(t, lint(t, index, tt.patterns...), tt.want)
		})
	}
	_, err := index.Lint(stability.LintArgs{Require: []string{"./nope/..."}})
	if !errors.Is(err, stability.ErrNoPackageMatch) {
		t.Errorf("err = %v, want ErrNoPackageMatch", err)
	}
}

func TestLoadErrors(t *testing.T) {
	_, err := stability.Load(stability.LoadArgs{Dir: dt.DirPath(t.TempDir())})
	if !errors.Is(err, stability.ErrNoGoMod) || !errors.Is(err, stability.ErrLoadIndex) {
		t.Errorf("err = %v, want ErrNoGoMod and ErrLoadIndex", err)
	}
	_, err = stability.Load(stability.LoadArgs{Dir: writeModule(t, map[string]string{"m.go": "package m\n\nfunc {\n"})})
	if !errors.Is(err, stability.ErrParseGoFile) {
		t.Errorf("err = %v, want ErrParseGoFile", err)
	}
}

func TestMembersOfCompositeTypes(t *testing.T) {
	index := load(t, map[string]string{"m.go": `package m

type S struct {
	Ptr  *struct{ A int }
	Map  map[string]struct{ B int }
	Chan chan struct{ C int }
	Paren (struct{ D int })
	pkg.Embedded
	Generic[int]
	Two[int, string]
}
`})
	got := []string{}
	for _, sym := range index.Packages[0].Symbols {
		got = append(got, sym.Name)
	}
	assertLines(t, got, []string{
		"S", "S.Ptr", "S.Ptr.A", "S.Map", "S.Map.B", "S.Chan", "S.Chan.C", "S.Paren", "S.Paren.D",
		"S.Embedded", "S.Generic", "S.Two",
	})
}
