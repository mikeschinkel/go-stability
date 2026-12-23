package stability

import (
	"go/ast"
	"regexp"
	"slices"
	"strings"
)

// SpecVersion is a version of the Go Stability spec, written vMAJOR.MINOR. It
// has no patch number, because a patch changes only the spec's wording.
type SpecVersion string

// SpecV0_1 is the first version of the spec.
const SpecV0_1 SpecVersion = "v0.1"

// SpecVersions returns every spec version this package can read, oldest first.
func SpecVersions() []SpecVersion {
	return []SpecVersion{SpecV0_1}
}

var (
	specRegex     = regexp.MustCompile(`^//stability:spec(\s+(.*))?$`)
	nearSpecRegex = regexp.MustCompile(`(?i)^//\s*stability\s*:\s*spec\b`)
)

// readSpec reads the file's //stability:spec line, which says which version of
// the spec every contract in the file follows.
func (r *fileReader) readSpec() {
	var count int

	for _, group := range r.file.Comments {
		for _, c := range group.List {
			if !nearSpecRegex.MatchString(c.Text) {
				continue
			}
			count++
			r.readSpecLine(c, count)
		}
	}
	r.specFound = count > 0
}

func (r *fileReader) readSpecLine(c *ast.Comment, count int) {
	var m []string
	var version SpecVersion

	line := lineOf(r.fset, c.Pos())
	m = specRegex.FindStringSubmatch(strings.TrimRight(c.Text, " \t\r"))
	switch {
	case m == nil:
		r.addSpecProblem(line, "write the line as //stability:spec "+string(newestSpec())+", with no space after //")
		goto end
	case count > 1:
		r.addSpecProblem(line, "a file can state only one spec version")
		goto end
	case c.Pos() > r.file.Package:
		r.addSpecProblem(line, "//stability:spec must be above the package line")
		goto end
	}
	version = SpecVersion(strings.TrimSpace(m[2]))
	if !slices.Contains(SpecVersions(), version) {
		r.addSpecProblem(line, "unknown spec version "+quote(string(version))+"; this tool reads "+specNames())
		goto end
	}
	r.spec = version
end:
	return
}

// checkSpec reports a file that has a contract and no spec version, at its
// first contract.
func (r *fileReader) checkSpec() {
	if r.firstContract == 0 || r.specFound {
		goto end
	}
	r.add(Problem{
		Kind:    MissingSpecVersion,
		Line:    r.firstContract,
		Message: "a file with a contract needs a //stability:spec " + string(newestSpec()) + " line above its package line",
	})
end:
	return
}

func (r *fileReader) addSpecProblem(line int, message string) {
	r.add(Problem{Kind: BadSpecVersion, Line: line, Message: message})
}

func newestSpec() SpecVersion {
	versions := SpecVersions()
	return versions[len(versions)-1]
}

func specNames() string {
	var names []string

	for _, version := range SpecVersions() {
		names = append(names, string(version))
	}
	return strings.Join(names, ", ")
}
