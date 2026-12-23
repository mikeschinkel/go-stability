package stability

import (
	"go/ast"
	"regexp"
	"slices"
	"strings"
)

var (
	stabilityRegex = regexp.MustCompile(`^//stability:(\S*)(?:\s+(.*))?$`)
	// spacedStabilityRegex finds a directive Go would read as an ordinary
	// comment, because a space follows the slashes.
	spacedStabilityRegex = regexp.MustCompile(`^//\s+stability:(spec|none)\b`)
)

// readDirectives reads the file's //stability: line. It either names the spec
// version every contract in the file follows, or says that the file
// deliberately has no contracts.
func (r *fileReader) readDirectives() {
	for _, group := range r.file.Comments {
		for _, c := range group.List {
			r.readDirective(c)
		}
	}
}

func (r *fileReader) readDirective(c *ast.Comment) {
	var m []string
	var first bool

	text := strings.TrimRight(c.Text, " \t\r")
	line := lineOf(r.fset, c.Pos())
	m = spacedStabilityRegex.FindStringSubmatch(text)
	if m != nil {
		r.directives++
		r.addDirectiveProblem(line, "write the line as //stability:"+m[1]+", with no space after //")
		goto end
	}
	m = stabilityRegex.FindStringSubmatch(text)
	if m == nil {
		goto end
	}
	first = r.directives == 0
	r.directives++
	switch {
	case m[1] != "spec" && m[1] != "none":
		r.addDirectiveProblem(line, "unknown directive //stability:"+m[1]+"; use //stability:spec or //stability:none")
	case !first:
		r.addDirectiveProblem(line, "a file can have only one //stability: line")
	case c.Pos() > r.file.Package:
		r.addDirectiveProblem(line, "//stability:"+m[1]+" must be above the package line")
	case m[1] == "none":
		r.info.NoContracts = true
		r.info.Reason = m[2]
	default:
		r.readSpecVersion(line, SpecVersion(m[2]))
	}
end:
	return
}

func (r *fileReader) readSpecVersion(line int, version SpecVersion) {
	var message string

	switch {
	case slices.Contains(SpecVersions(), version):
		r.info.SpecVersion = version
		goto end
	case slices.Contains(publishedSpecs, version):
		message = "spec version " + string(version) + " is no longer supported"
	default:
		message = "unknown spec version " + quote(string(version))
	}
	r.add(Problem{Kind: BadSpecVersion, Line: line, Message: message + "; this tool reads " + specNames()})
end:
	return
}

// checkDirectives compares the file's //stability: line with its contracts.
func (r *fileReader) checkDirectives() {
	switch {
	case r.info.contractLine == 0:
		goto end
	case r.info.NoContracts:
		r.add(Problem{
			Kind:    UnexpectedContract,
			Line:    r.info.contractLine,
			Message: "the file is marked //stability:none, so it can't have a contract",
		})
	case r.directives == 0:
		r.add(Problem{
			Kind:    MissingSpecVersion,
			Line:    r.info.contractLine,
			Message: "a file with a contract needs a //stability:spec " + string(newestSpec()) + " line above its package line",
		})
	}
end:
	return
}

func (r *fileReader) addDirectiveProblem(line int, message string) {
	r.add(Problem{Kind: BadDirective, Line: line, Message: message})
}
