package stability

import (
	"path"
	"slices"
	"strings"
)

const allPackages = "./..."

// match returns the packages any of the patterns choose, each once. With no
// patterns it returns every importable package, if there are any.
func (x *Index) match(patterns []string) (packages []Package, err error) {
	var chosen []bool
	var found bool

	chosen = make([]bool, len(x.Packages))
	if len(patterns) == 0 {
		x.choose(allPackages, chosen)
	}
	for _, pattern := range patterns {
		found = x.choose(pattern, chosen)
		if !found {
			err = NewErr(ErrNoPackageMatch, "pattern", pattern, "module", x.Module)
			goto end
		}
	}
	for i, pkg := range x.Packages {
		if chosen[i] {
			packages = append(packages, pkg)
		}
	}
end:
	return packages, err
}

// choose marks the packages pattern matches and reports whether there are any.
func (x *Index) choose(pattern string, chosen []bool) (found bool) {
	var dir string
	var tree bool

	dir = x.patternDir(pattern)
	dir, tree = strings.CutSuffix(dir, "...")
	dir = path.Clean(dir)
	for i, pkg := range x.Packages {
		if !matchDir(string(pkg.Dir), dir, tree) {
			continue
		}
		found = true
		if tree && !pkg.importable() {
			continue
		}
		chosen[i] = true
	}
	return found
}

// patternDir returns the pattern relative to the module root.
func (x *Index) patternDir(pattern string) (dir string) {
	dir = strings.ReplaceAll(pattern, `\`, "/")
	if dir == x.Module {
		dir = "."
	}
	return strings.TrimPrefix(dir, x.Module+"/")
}

func matchDir(pkgDir, dir string, tree bool) (matched bool) {
	switch {
	case pkgDir == dir:
		matched = true
	case !tree:
		matched = false
	default:
		matched = dir == "." || strings.HasPrefix(pkgDir, dir+"/")
	}
	return matched
}

// importable reports whether another module could import the package.
func (p Package) importable() bool {
	return p.Name != "main" && !slices.Contains(strings.Split(string(p.Dir), "/"), "internal")
}
