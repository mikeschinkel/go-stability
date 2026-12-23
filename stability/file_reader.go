package stability

import (
	"go/ast"
	"go/token"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

// fileReader finds the exported symbols in one file and reads their contracts.
type fileReader struct {
	fset     *token.FileSet
	file     *ast.File
	rel      dt.RelFilepath
	owned    map[*ast.CommentGroup]bool
	symbols  []Symbol
	problems []Problem

	info       File
	directives int // How many //stability: lines the file has.
	slots      []draftSlot
}

// parent is what a member can inherit from: a type, a field that is itself a
// struct, or a parenthesized const, var or type group.
type parent struct {
	name     string    // Empty for a group.
	contract *Contract // Nil when it has none.
	declared bool      // It has a block, even an invalid one.
	slot     int       // Its place in the file's slots.
}

func newFileReader(fset *token.FileSet, file *ast.File, rel dt.RelFilepath) *fileReader {
	return &fileReader{fset: fset, file: file, rel: rel, info: File{Path: rel}, owned: map[*ast.CommentGroup]bool{}}
}

func (r *fileReader) read() {
	r.readDirectives()
	for _, decl := range r.file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			r.readFunc(d)
		case *ast.GenDecl:
			r.readGenDecl(d)
		}
	}
	r.findUnattached()
	r.checkDirectives()
}

func (r *fileReader) readFunc(d *ast.FuncDecl) {
	var receiver string

	if !d.Name.IsExported() {
		goto end
	}
	if d.Recv == nil {
		r.addSymbol(Symbol{Name: d.Name.Name, Kind: FuncSymbol}, d.Name, place{d.Pos(), d.Doc}, nil)
		goto end
	}
	receiver = receiverName(d.Recv)
	if !ast.IsExported(receiver) {
		goto end
	}
	// A method is declared on its own, so it needs its own contract.
	r.addSymbol(Symbol{Name: receiver + "." + d.Name.Name, Kind: MethodSymbol, Parent: receiver}, d.Name, place{d.Pos(), d.Doc}, nil)
end:
	return
}

func receiverName(recv *ast.FieldList) (name string) {
	if len(recv.List) > 0 {
		name = baseName(recv.List[0].Type)
	}
	return name
}

// baseName returns the name of a type without its pointer, package or type
// arguments, or "" when it has none.
func baseName(expr ast.Expr) (name string) {
	switch t := expr.(type) {
	case *ast.Ident:
		name = t.Name
	case *ast.StarExpr:
		name = baseName(t.X)
	case *ast.ParenExpr:
		name = baseName(t.X)
	case *ast.IndexExpr:
		name = baseName(t.X)
	case *ast.IndexListExpr:
		name = baseName(t.X)
	case *ast.SelectorExpr:
		name = t.Sel.Name
	}
	return name
}

func (r *fileReader) readGenDecl(d *ast.GenDecl) {
	var group *parent

	if d.Tok == token.IMPORT {
		goto end
	}
	if d.Lparen.IsValid() {
		group = r.readGroup(d)
	}
	for _, spec := range d.Specs {
		switch s := spec.(type) {
		case *ast.ValueSpec:
			r.readValues(d, s, group)
		case *ast.TypeSpec:
			r.readType(s, specPlace(d, s, s.Doc), group)
		}
	}
end:
	return
}

// place is where a declaration starts and the doc comment above it.
type place struct {
	pos token.Pos
	doc *ast.CommentGroup
}

// specPlace returns a declaration's place. Without parentheses, the parser
// leaves the doc comment on the GenDecl.
func specPlace(d *ast.GenDecl, spec ast.Spec, doc *ast.CommentGroup) (at place) {
	at = place{spec.Pos(), doc}
	if !d.Lparen.IsValid() {
		at = place{d.Pos(), d.Doc}
	}
	return at
}

func (r *fileReader) readGroup(d *ast.GenDecl) *parent {
	var sym Symbol
	var declared bool

	sym = Symbol{Name: d.Tok.String() + " group"}
	declared = r.attach(&sym, d.Doc, nil)
	r.slots = append(r.slots, draftSlot{place: place{d.Pos(), d.Doc}, name: sym.Name, declared: declared, group: true, parent: noSlot})
	return &parent{contract: sym.Contract, declared: declared, slot: len(r.slots) - 1}
}

func (r *fileReader) readValues(d *ast.GenDecl, s *ast.ValueSpec, group *parent) {
	var kind SymbolKind

	kind = VarSymbol
	if d.Tok == token.CONST {
		kind = ConstSymbol
	}
	for _, name := range s.Names {
		if name.IsExported() {
			r.addSymbol(Symbol{Name: name.Name, Kind: kind}, name, specPlace(d, s, s.Doc), group)
		}
	}
}

func (r *fileReader) readType(s *ast.TypeSpec, at place, group *parent) {
	var p *parent

	if !s.Name.IsExported() {
		goto end
	}
	p = r.addSymbol(Symbol{Name: s.Name.Name, Kind: TypeSymbol}, s.Name, at, group)
	r.readMembers(s.Type, p)
end:
	return
}

// readMembers reads the fields of a struct or the methods of an interface,
// looking through pointers, slices, arrays, maps and channels to a struct
// written in place.
func (r *fileReader) readMembers(expr ast.Expr, p *parent) {
	switch t := expr.(type) {
	case *ast.StructType:
		for _, field := range t.Fields.List {
			r.readField(field, p)
		}
	case *ast.InterfaceType:
		for _, method := range t.Methods.List {
			r.readInterfaceMethod(method, p)
		}
	case *ast.StarExpr:
		r.readMembers(t.X, p)
	case *ast.ParenExpr:
		r.readMembers(t.X, p)
	case *ast.ArrayType:
		r.readMembers(t.Elt, p)
	case *ast.MapType:
		r.readMembers(t.Value, p)
	case *ast.ChanType:
		r.readMembers(t.Value, p)
	}
}

func (r *fileReader) readField(field *ast.Field, p *parent) {
	var name string
	var self *parent

	if len(field.Names) == 0 {
		name = baseName(field.Type)
		if ast.IsExported(name) {
			r.addMember(name, FieldSymbol, field.Type, place{field.Pos(), field.Doc}, p)
		}
		goto end
	}
	for _, ident := range field.Names {
		if !ident.IsExported() {
			continue
		}
		self = r.addMember(ident.Name, FieldSymbol, ident, place{field.Pos(), field.Doc}, p)
		r.readMembers(field.Type, self)
	}
end:
	return
}

// readInterfaceMethod reads a method. An embedded interface or a type union
// has no name of its own; it is part of the interface's contract.
func (r *fileReader) readInterfaceMethod(method *ast.Field, p *parent) {
	for _, ident := range method.Names {
		if ident.IsExported() {
			r.addMember(ident.Name, InterfaceMethodSymbol, ident, place{method.Pos(), method.Doc}, p)
		}
	}
}

func (r *fileReader) addMember(name string, kind SymbolKind, node ast.Node, at place, p *parent) *parent {
	return r.addSymbol(Symbol{Name: p.name + "." + name, Kind: kind, Parent: p.name}, node, at, p)
}

// addSymbol reads the symbol's contract, adds it to the index, and returns
// what the symbol's own members can inherit.
func (r *fileReader) addSymbol(sym Symbol, node ast.Node, at place, p *parent) *parent {
	var declared bool
	var slot draftSlot

	sym.File = r.rel
	sym.Line = lineOf(r.fset, node.Pos())
	declared = r.attach(&sym, at.doc, p)
	if !declared && p != nil && p.declared {
		r.add(Problem{
			Kind:    MissingContract,
			Line:    sym.Line,
			Symbol:  sym.Name,
			Message: "needs its own contract or // Contract: inherit, because " + p.describe() + " has a contract",
		})
		sym.reported = true
	}
	r.symbols = append(r.symbols, sym)
	slot = draftSlot{place: at, name: sym.Name, method: sym.Kind == MethodSymbol, owner: sym.Parent, declared: declared, parent: noSlot}
	if p != nil {
		slot.parent = p.slot
	}
	r.slots = append(r.slots, slot)
	return &parent{name: sym.Name, contract: sym.Contract, declared: declared, slot: len(r.slots) - 1}
}

func (p *parent) describe() (name string) {
	name = p.name
	if name == "" {
		name = "its group"
	}
	return name
}

// attach reads the contract in doc into sym and reports whether there is one,
// valid or not.
func (r *fileReader) attach(sym *Symbol, doc *ast.CommentGroup, p *parent) (declared bool) {
	var b block
	var problems []Problem
	var more []Problem

	if doc != nil {
		r.owned[doc] = true
	}
	b, problems = readBlock(r.fset, doc)
	if !b.found {
		goto end
	}
	declared = true
	r.noteContract(b.line)
	switch {
	case b.inherit:
		more = inherit(sym, b, p)
	case len(b.fields) > 0 || len(problems) == 0:
		sym.Contract, more = readContract(b, goSource)
	}
	sym.reported = sym.Contract == nil
	for _, problem := range append(problems, more...) {
		problem.Symbol = sym.Name
		r.add(problem)
	}
end:
	return declared
}

func inherit(sym *Symbol, b block, p *parent) (problems []Problem) {
	var message string

	switch {
	case p == nil:
		message = "nothing to inherit; only struct fields, interface methods and members of a const, var or type group can inherit"
	case !p.declared:
		message = "nothing to inherit; " + p.describe() + " has no contract"
	default:
		sym.Contract = p.contract
		sym.Inherited = true
	}
	if message != "" {
		problems = append(problems, Problem{Kind: NothingToInherit, Line: b.line, Message: message})
	}
	return problems
}

// findUnattached reports contracts no exported symbol owns, such as one a
// blank line separates from its declaration.
func (r *fileReader) findUnattached() {
	for _, group := range r.file.Comments {
		if r.owned[group] {
			continue
		}
		for _, c := range group.List {
			r.checkUnattached(c)
		}
	}
}

func (r *fileReader) checkUnattached(c *ast.Comment) {
	text := strings.TrimRight(c.Text, " \t\r")
	if !blockStartRegex.MatchString(text) && !inheritRegex.MatchString(text) {
		goto end
	}
	r.noteContract(lineOf(r.fset, c.Pos()))
	r.add(Problem{
		Kind:    UnattachedContract,
		Line:    lineOf(r.fset, c.Pos()),
		Message: "contract is not in the doc comment directly above an exported symbol",
	})
end:
	return
}

// noteContract records the line of the file's first contract, valid or not.
func (r *fileReader) noteContract(line int) {
	if r.info.contractLine == 0 || line < r.info.contractLine {
		r.info.contractLine = line
	}
}

func (r *fileReader) add(p Problem) {
	p.File = r.rel
	r.problems = append(r.problems, p)
}
