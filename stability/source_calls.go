package stability

import (
	"go/ast"
	"go/token"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

// textFunctions are the standard library's functions whose literal arguments
// are text a person or program sees. A printer in Printf's style takes a
// template, and its contract is on the template.
var textFunctions = []string{
	"errors.New",
	"fmt.Errorf", "fmt.Print", "fmt.Printf", "fmt.Println",
	"fmt.Fprint", "fmt.Fprintf", "fmt.Fprintln",
	"log.Print", "log.Printf", "log.Println",
	"log.Fatal", "log.Fatalf", "log.Fatalln",
	"log.Panic", "log.Panicf", "log.Panicln",
}

// envFunctions are the functions whose first argument is the name of an
// environment variable.
var envFunctions = []string{"os.Getenv", "os.LookupEnv", "os.Setenv", "os.Unsetenv"}

var majorSuffixRegex = regexp.MustCompile(`^v\d+$`)

// sourceCall is a call in the source that uses text or an environment
// variable.
type sourceCall struct {
	kind   ContractKind
	file   dt.RelFilepath
	line   int
	values []string // The literal texts, or the variable's name.
	// unread means the call has an argument but no value that can be read from
	// the source.
	unread bool
}

// stringConstants holds a package's constants that are plain strings.
type stringConstants map[string]ast.Expr

// callFile is one file whose calls are read once its whole package is known.
type callFile struct {
	fset      *token.FileSet
	file      *ast.File
	rel       dt.RelFilepath
	pkgPath   string
	constants stringConstants
	functions []string // The module's own text functions.
}

func (s stringConstants) add(file *ast.File) {
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			s.addSpec(spec.(*ast.ValueSpec))
		}
	}
}

func (s stringConstants) addSpec(spec *ast.ValueSpec) {
	for i, name := range spec.Names {
		if i < len(spec.Values) {
			s[name.Name] = spec.Values[i]
		}
	}
}

// calls returns the file's calls that use text or environment variables.
func (f callFile) calls() (calls []sourceCall) {
	ast.Inspect(f.file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if ok {
			calls = append(calls, f.readCall(call)...)
		}
		return true
	})
	return calls
}

func (f callFile) readCall(call *ast.CallExpr) (calls []sourceCall) {
	var found sourceCall
	var args []ast.Expr

	args = call.Args
	switch {
	case len(args) == 0:
		goto end
	case f.matches(call.Fun, textFunctions) || f.matches(call.Fun, f.functions) || f.isTemplateParse(call.Fun):
		found.kind = TextContract
	case f.matches(call.Fun, envFunctions):
		found.kind = EnvContract
		args = args[:1]
	default:
		goto end
	}
	found.file = f.rel
	found.line = lineOf(f.fset, call.Pos())
	for _, arg := range args {
		value, ok := f.text(arg, 0)
		if ok && strings.TrimSpace(value) != "" {
			found.values = append(found.values, value)
		}
		found.unread = found.unread || !ok
	}
	// Values beside a template are not text of their own.
	found.unread = found.unread && len(found.values) == 0
	if found.unread || len(found.values) > 0 {
		calls = append(calls, found)
	}
end:
	return calls
}

// maxConstantDepth stops a constant that is defined by itself, which does not
// compile, from being followed forever.
const maxConstantDepth = 20

// text returns the string expr holds, if the source says what it is. For
// fmt.Sprintf that is its template.
func (f callFile) text(expr ast.Expr, depth int) (value string, ok bool) {
	var left, right string
	var constant ast.Expr
	var err error

	if depth > maxConstantDepth {
		goto end
	}
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind == token.STRING {
			value, err = strconv.Unquote(e.Value)
			ok = err == nil
		}
	case *ast.ParenExpr:
		value, ok = f.text(e.X, depth+1)
	case *ast.BinaryExpr:
		left, ok = f.text(e.X, depth+1)
		if !ok || e.Op != token.ADD {
			ok = false
			goto end
		}
		right, ok = f.text(e.Y, depth+1)
		value = left + right
	case *ast.Ident:
		constant, ok = f.constants[e.Name]
		if ok {
			value, ok = f.text(constant, depth+1)
		}
	case *ast.CallExpr:
		if len(e.Args) > 0 && f.matches(e.Fun, []string{"fmt.Sprintf"}) {
			value, ok = f.text(e.Args[0], depth+1)
		}
	}
end:
	if !ok {
		value = ""
	}
	return value, ok
}

// matches reports whether fun is one of the functions, each written as its
// package's import path, a dot and its name, or as ".Name" for a method.
func (f callFile) matches(fun ast.Expr, functions []string) (matched bool) {
	for _, function := range functions {
		dot := strings.LastIndex(function, ".")
		if f.isFunction(fun, function[:dot], function[dot+1:]) {
			matched = true
			goto end
		}
	}
end:
	return matched
}

func (f callFile) isFunction(fun ast.Expr, pkgPath, name string) (matched bool) {
	switch e := fun.(type) {
	case *ast.Ident:
		matched = pkgPath == f.pkgPath && e.Name == name
	case *ast.SelectorExpr:
		if e.Sel.Name != name {
			goto end
		}
		if pkgPath == "" {
			matched = f.importPaths(e.X) == nil
			goto end
		}
		matched = slices.Contains(f.importPaths(e.X), pkgPath)
	}
end:
	return matched
}

// isTemplateParse reports whether fun is the Parse method of a text/template
// or html/template template.
func (f callFile) isTemplateParse(fun ast.Expr) (matched bool) {
	if !f.isFunction(fun, "", "Parse") {
		goto end
	}
	for _, spec := range f.file.Imports {
		switch importPath(spec) {
		case "text/template", "html/template":
			matched = true
		}
	}
end:
	return matched
}

// importPaths returns the imports that expr can name, or nil if it is not a
// package.
func (f callFile) importPaths(expr ast.Expr) (paths []string) {
	ident, ok := expr.(*ast.Ident)
	if !ok {
		goto end
	}
	for _, spec := range f.file.Imports {
		if slices.Contains(importNames(spec), ident.Name) {
			paths = append(paths, importPath(spec))
		}
	}
end:
	return paths
}

func importPath(spec *ast.ImportSpec) string {
	// The parser has checked that it is a valid string.
	value, _ := strconv.Unquote(spec.Path.Value)
	return value
}

// importNames returns the names an import can have in the file. Without a name
// of its own the package decides, which the import's path only suggests:
// github.com/example/go-cliutil/v2 is probably cliutil.
func importNames(spec *ast.ImportSpec) (names []string) {
	var dir string

	if spec.Name != nil {
		names = []string{spec.Name.Name}
		goto end
	}
	dir = importPath(spec)
	if majorSuffixRegex.MatchString(path.Base(dir)) {
		dir = path.Dir(dir)
	}
	dir = path.Base(dir)
	names = []string{dir, strings.TrimPrefix(dir, "go-"), strings.TrimSuffix(dir, "-go")}
end:
	return names
}
