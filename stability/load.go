//stability:spec v0.1

package stability

import (
	"cmp"
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mikeschinkel/go-dt"
	"golang.org/x/mod/modfile"
)

const goModFile = dt.RelFilepath("go.mod")

// LoadArgs says what Load reads.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type LoadArgs struct {
	// Dir is the module's root, the directory that holds its go.mod.
	//
	// Contract: inherit
	Dir dt.DirPath
	// TextFunctions names more functions whose literal arguments are text that
	// needs a contract, such as "example.com/term.Printf", or ".Printf" for a
	// method of that name. The ones in errors, fmt and log are known.
	//
	// Contract: inherit
	TextFunctions []string
}

// Load reads every package in a module and the contracts on its exported
// symbols. It parses source without building it, so it reads the files for
// every operating system. It leaves out tests, nested modules, files marked
// "//go:build ignore", and directories go itself ignores: vendor, testdata,
// and names that start with "." or "_".
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func Load(args LoadArgs) (index *Index, err error) {
	var files []dt.RelFilepath

	l := loader{
		dir:      args.Dir,
		fset:     token.NewFileSet(),
		index:    &Index{Version: IndexVersion, Packages: []Package{}, sources: map[dt.RelFilepath]source{}},
		packages: map[packageKey]*Package{},

		constants: map[packageKey]stringConstants{},
	}
	err = validateTextFunctions(args.TextFunctions)
	if err != nil {
		goto end
	}
	l.functions = args.TextFunctions
	l.index.Module, err = readModulePath(args.Dir)
	if err != nil {
		goto end
	}
	files, err = goFiles(args.Dir)
	if err != nil {
		goto end
	}
	for _, file := range files {
		err = l.loadFile(file)
		if err != nil {
			goto end
		}
	}
	err = l.loadContracts()
	if err != nil {
		goto end
	}
	l.finish()
	index = l.index
end:
	if err != nil {
		err = WithErr(err, ErrLoadIndex, "dir", args.Dir)
	}
	return index, err
}

func readModulePath(dir dt.DirPath) (module string, err error) {
	var data []byte

	data, err = dt.FilepathJoin(dir, goModFile).ReadFile()
	if err != nil {
		err = NewErr(ErrNoGoMod, err)
		goto end
	}
	module = modfile.ModulePath(data)
	if module == "" {
		err = NewErr(ErrNoGoMod)
	}
end:
	return module, err
}

// goFiles returns the module's Go source files, relative to its root and
// slash-separated.
func goFiles(dir dt.DirPath) (files []dt.RelFilepath, err error) {
	var entry dt.DirEntry
	var skip bool

	for entry, err = range dir.Walk() {
		if err != nil {
			err = NewErr(dt.ErrFileSystem, "path", entry.Rel, err)
			goto end
		}
		if entry.IsDir() {
			skip, err = skipDir(dir, entry)
			if err != nil {
				goto end
			}
			if skip {
				entry.SkipDir()
			}
			continue
		}
		if isSourceFile(path.Base(filepath.ToSlash(string(entry.Rel)))) {
			files = append(files, dt.RelFilepath(filepath.ToSlash(string(entry.Rel))))
		}
	}
end:
	return files, err
}

func skipDir(root dt.DirPath, entry dt.DirEntry) (skip bool, err error) {
	name := path.Base(filepath.ToSlash(string(entry.Rel)))
	if name == "vendor" || name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
		skip = true
		goto end
	}
	// A directory with its own go.mod is another module.
	skip, err = dt.FilepathJoin3(root, entry.Rel, goModFile).Exists()
end:
	return skip, err
}

func isSourceFile(name string) bool {
	return strings.HasSuffix(name, ".go") &&
		!strings.HasSuffix(name, "_test.go") &&
		!strings.HasPrefix(name, ".") &&
		!strings.HasPrefix(name, "_")
}

type packageKey struct {
	dir  string
	name string
}

type loader struct {
	dir      dt.DirPath
	fset     *token.FileSet
	index    *Index
	packages map[packageKey]*Package
	// constants holds each package's, which its files share.
	constants map[packageKey]stringConstants
	callFiles []callFile
	functions []string
}

func (l *loader) loadFile(rel dt.RelFilepath) (err error) {
	var src []byte
	var file *ast.File
	var fr *fileReader

	src, err = dt.FilepathJoin(l.dir, rel).ReadFile()
	if err != nil {
		err = NewErr(dt.ErrFailedToReadFile, "file", rel, err)
		goto end
	}
	file, err = parser.ParseFile(l.fset, string(rel), src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		err = NewErr(ErrParseGoFile, err)
		goto end
	}
	if isIgnored(file) {
		goto end
	}
	fr = newFileReader(l.fset, file, rel)
	fr.read()
	l.index.sources[rel] = source{text: src, fset: l.fset, file: file, slots: fr.slots, directives: fr.directives}
	l.addFile(file.Name.Name, fr)
	l.index.problems = append(l.index.problems, fr.problems...)
end:
	return err
}

// isIgnored reports whether the file is marked //go:build ignore.
func isIgnored(file *ast.File) (ignored bool) {
	for _, group := range file.Comments {
		if group.Pos() > file.Package {
			goto end
		}
		for _, c := range group.List {
			if isIgnoreLine(c.Text) {
				ignored = true
				goto end
			}
		}
	}
end:
	return ignored
}

func isIgnoreLine(text string) (ignored bool) {
	var expr constraint.Expr
	var tag *constraint.TagExpr
	var ok bool
	var err error

	if !constraint.IsGoBuild(text) {
		goto end
	}
	expr, err = constraint.Parse(text)
	if err != nil {
		// A bad build line is for go vet to report; read the file.
		goto end
	}
	tag, ok = expr.(*constraint.TagExpr)
	ignored = ok && tag.Tag == "ignore"
end:
	return ignored
}

func (l *loader) addFile(name string, fr *fileReader) {
	var key packageKey
	var pkg *Package
	var found bool

	key = packageKey{dir: path.Dir(string(fr.rel)), name: name}
	pkg, found = l.packages[key]
	if !found {
		pkg = &Package{
			ImportPath: path.Join(l.index.Module, key.dir),
			Name:       name,
			Dir:        dt.PathSegments(key.dir),
			Files:      []File{},
			Symbols:    []Symbol{},
		}
		l.packages[key] = pkg
	}
	l.addCalls(key, pkg.ImportPath, fr)
	pkg.Files = append(pkg.Files, fr.info)
	pkg.Symbols = append(pkg.Symbols, fr.symbols...)
}

// addCalls keeps the file until every constant in its package is known.
func (l *loader) addCalls(key packageKey, importPath string, fr *fileReader) {
	constants, found := l.constants[key]
	if !found {
		constants = stringConstants{}
		l.constants[key] = constants
	}
	constants.add(fr.file)
	l.callFiles = append(l.callFiles, callFile{
		fset: l.fset, file: fr.file, rel: fr.rel, pkgPath: importPath, constants: constants, functions: l.functions,
	})
}

// loadContracts reads the module's contracts file, if it has one.
func (l *loader) loadContracts() (err error) {
	var exists bool
	var data []byte
	var r *contractsReader

	path := dt.FilepathJoin(l.dir, ContractsPath)
	exists, err = path.Exists()
	if err != nil || !exists {
		goto end
	}
	data, err = path.ReadFile()
	if err != nil {
		err = NewErr(dt.ErrFailedToReadFile, "file", ContractsPath, err)
		goto end
	}
	r = newContractsReader(l.dir)
	r.read(data)
	l.index.Contracts = r.file
	l.index.missing = r.missing
	l.index.root = r.root
	l.index.schemas = r.schemas
	l.index.described = r.described
	l.index.problems = append(l.index.problems, r.problems...)
end:
	return err
}

func (l *loader) finish() {
	for _, pkg := range l.packages {
		l.index.problems = append(l.index.problems, pkg.checkParents()...)
	}
	for _, pkg := range l.packages {
		slices.SortStableFunc(pkg.Symbols, func(a, b Symbol) int {
			return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
		})
		l.index.Packages = append(l.index.Packages, *pkg)
	}
	slices.SortFunc(l.index.Packages, func(a, b Package) int {
		return cmp.Or(cmp.Compare(a.Dir, b.Dir), cmp.Compare(a.Name, b.Name))
	})
	for _, file := range l.callFiles {
		l.index.calls = append(l.index.calls, file.calls()...)
	}
	sortProblems(l.index.problems)
}
