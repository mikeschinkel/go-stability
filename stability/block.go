package stability

import (
	"go/ast"
	"go/token"
	"regexp"
	"strings"
)

var (
	blockStartRegex   = regexp.MustCompile(`^//\s+Contract:\s*$`)
	inheritRegex      = regexp.MustCompile(`^//\s+Contract:\s+inherit\s*$`)
	startTextRegex    = regexp.MustCompile(`^//\s+Contract:\s*\S`)
	nearStartRegex    = regexp.MustCompile(`(?i)^//\s*contracts?\s*:\s*$`)
	fieldRegex        = regexp.MustCompile(`^//\s+-\s+(\w+):\s*(.+)$`)
	emptyFieldRegex   = regexp.MustCompile(`^//\s+-\s+(\w+):\s*$`)
	blankRegex        = regexp.MustCompile(`^//\s*$`)
	directiveRegex    = regexp.MustCompile(`^//[a-z0-9]+(:|\s|$)`)
	starContractRegex = regexp.MustCompile(`(?m)^[\s/*]*Contract:(\s+inherit)?\s*$`)
)

// blockField is one "- Name: value" line.
type blockField struct {
	name  string
	value string
	line  int
}

// block is a Contract: block as written, before its values are checked.
type block struct {
	line    int
	found   bool // a block starts here, well formed or not
	inherit bool
	fields  []blockField
}

type blockState int

const (
	beforeBlock blockState = iota
	inBlock
	afterBlock
)

// blockReader reads the block in one doc comment a line at a time.
type blockReader struct {
	block    block
	state    blockState
	problems []Problem
}

// readBlock reads the Contract: block in a doc comment, if it has one.
func readBlock(fset *token.FileSet, doc *ast.CommentGroup) (b block, problems []Problem) {
	var r blockReader

	if doc == nil {
		goto end
	}
	for _, c := range doc.List {
		r.readComment(c.Text, lineOf(fset, c.Pos()))
	}
	b = r.block
	problems = r.problems
end:
	return b, problems
}

func (r *blockReader) readComment(text string, line int) {
	if strings.HasPrefix(text, "//") {
		r.readLine(strings.TrimRight(text, " \t\r"), line)
		goto end
	}
	if starContractRegex.MatchString(text) {
		r.start(line)
		r.state = afterBlock
		r.add(MalformedContract, line, "write the contract in // comments, not /* */")
	}
end:
	return
}

func (r *blockReader) readLine(text string, line int) {
	switch r.state {
	case beforeBlock:
		r.readBefore(text, line)
	case inBlock:
		r.readInside(text, line)
	case afterBlock:
		r.readAfter(text, line)
	}
}

func (r *blockReader) readBefore(text string, line int) {
	switch {
	case blockStartRegex.MatchString(text):
		r.start(line)
	case inheritRegex.MatchString(text):
		r.start(line)
		r.block.inherit = true
		r.state = afterBlock
	case startTextRegex.MatchString(text):
		r.start(line)
		r.state = afterBlock
		r.add(MalformedContract, line, `only "inherit" may follow Contract: on its line`)
	case nearStartRegex.MatchString(text):
		r.start(line)
		r.add(MalformedContract, line, `write the first line as "// Contract:"`)
	}
}

func (r *blockReader) readInside(text string, line int) {
	var m []string

	m = fieldRegex.FindStringSubmatch(text)
	if m != nil {
		r.block.fields = append(r.block.fields, blockField{name: m[1], value: m[2], line: line})
		goto end
	}
	m = emptyFieldRegex.FindStringSubmatch(text)
	switch {
	case m != nil:
		// Kept, so that a required field is not also reported as missing.
		r.block.fields = append(r.block.fields, blockField{name: m[1], line: line})
		r.add(MalformedContract, line, m[1]+" has no value")
	case blankRegex.MatchString(text), directiveRegex.MatchString(text):
		r.state = afterBlock
	case blockStartRegex.MatchString(text), inheritRegex.MatchString(text):
		r.add(DuplicateContract, line, "a symbol can have only one contract")
		r.state = afterBlock
	default:
		r.add(MalformedContract, line, `expected "// - Field: value" or a blank // line to end the contract`)
	}
end:
	return
}

func (r *blockReader) readAfter(text string, line int) {
	var m []string

	if blockStartRegex.MatchString(text) || inheritRegex.MatchString(text) {
		r.add(DuplicateContract, line, "a symbol can have only one contract")
		goto end
	}
	m = fieldRegex.FindStringSubmatch(text)
	if m != nil && isField(m[1]) {
		r.add(MalformedContract, line, m[1]+" is outside the contract; fields must directly follow the // Contract: line")
	}
end:
	return
}

func (r *blockReader) start(line int) {
	r.block.found = true
	r.block.line = line
	r.state = inBlock
}

func (r *blockReader) add(kind ProblemKind, line int, message string) {
	r.problems = append(r.problems, Problem{Kind: kind, Line: line, Message: message})
}

func lineOf(fset *token.FileSet, pos token.Pos) int {
	return fset.PositionFor(pos, false).Line
}
