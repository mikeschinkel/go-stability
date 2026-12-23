package stability

import (
	"path"
	"regexp"
	"strings"
)

var typeArgsRegex = regexp.MustCompile(`\[.*\]`)

type symbolKey struct {
	packageKey
	symbol string
}

// symbolComparer compares the Go symbols of two versions of a module.
type symbolComparer struct {
	before, after *Index
	old, new      map[symbolKey]Symbol
}

func newSymbolComparer(before, after *Index) *symbolComparer {
	return &symbolComparer{before: before, after: after, old: before.symbolMap(), new: after.symbolMap()}
}

// symbolMap returns the symbols by name. When files for different operating
// systems declare the same one, it takes the first that has a contract.
func (x *Index) symbolMap() map[symbolKey]Symbol {
	symbols := map[symbolKey]Symbol{}
	for _, pkg := range x.Packages {
		for _, sym := range pkg.Symbols {
			key := symbolKey{pkg.key(), sym.Name}
			other, found := symbols[key]
			if !found || (other.Contract == nil && sym.Contract != nil) {
				symbols[key] = sym
			}
		}
	}
	return symbols
}

func (p Package) key() packageKey {
	return packageKey{dir: string(p.Dir), name: p.Name}
}

// compare finds symbols that were added or removed, and contracts that
// changed.
func (s *symbolComparer) compare() (changes []Change) {
	for key, old := range s.old {
		current, kept := s.new[key]
		switch {
		case old.Contract == nil:
		case !kept:
			if !s.parentGone(key, old) {
				changes = append(changes, s.removed(key, old))
			}
		case old.Inherited && current.Inherited && s.hasParent(key, old):
			// The parent's contract is compared.
		default:
			changes = append(changes, relabeled(s.change(key, old, current))...)
		}
	}
	for key, sym := range s.new {
		_, found := s.old[key]
		if !found && sym.Contract != nil {
			change := s.change(key, Symbol{}, sym)
			change.Kind = Added
			change.Message = "added"
			changes = append(changes, change)
		}
	}
	return changes
}

// hasParent reports whether the symbol is a member of a type that has a
// contract.
func (s *symbolComparer) hasParent(key symbolKey, sym Symbol) bool {
	parent, found := s.old[symbolKey{key.packageKey, sym.Parent}]
	return found && parent.Contract != nil
}

// parentGone reports whether the symbol went with the type it belongs to.
func (s *symbolComparer) parentGone(key symbolKey, sym Symbol) bool {
	_, kept := s.new[symbolKey{key.packageKey, sym.Parent}]
	return s.hasParent(key, sym) && !kept
}

func (s *symbolComparer) removed(key symbolKey, old Symbol) (change Change) {
	change = s.change(key, old, old)
	change.Kind = Removed
	change.Line = 0
	change.Message = "removed"
	change.new = nil
	return change
}

func (s *symbolComparer) change(key symbolKey, old, current Symbol) Change {
	return Change{
		File: current.File, Line: current.Line, Symbol: current.Name, Package: path.Join(s.after.Module, key.dir),
		old: old.Contract, new: current.Contract,
		name: current.Name, packageName: key.name, parent: current.Parent,
	}
}

// typeChange returns the change that a message from apidiff describes, and
// false when compare covers it.
func (s *symbolComparer) typeChange(pkg packageKey, message string, compatible bool) (change Change, ok bool) {
	var old, current Symbol
	var known, kept bool

	name, text, _ := strings.Cut(message, ": ")
	name, part, _ := strings.Cut(name, ",")
	name = strings.NewReplacer("(", "", ")", "", "*", "").Replace(typeArgsRegex.ReplaceAllString(name, ""))
	old, known = s.old[symbolKey{pkg, name}]
	current, kept = s.new[symbolKey{pkg, name}]
	if part == "" && ((known && !kept) || (kept && !known && compatible)) {
		// The whole symbol was removed or added.
		goto end
	}
	if part != "" {
		text = name + ": " + strings.TrimSpace(part) + ": " + text
	}
	for !known || !kept {
		// The change is to a part that has no contract of its own, such as a
		// method that an interface didn't have.
		dot := strings.LastIndex(name, ".")
		if dot < 0 {
			break
		}
		if !strings.HasPrefix(text, name+": ") {
			text = name + ": " + text
		}
		name = name[:dot]
		old, known = s.old[symbolKey{pkg, name}]
		current, kept = s.new[symbolKey{pkg, name}]
	}
	if !known || !kept || old.Contract == nil {
		// Nothing was promised.
		goto end
	}
	change = s.change(symbolKey{pkg, name}, old, current)
	change.Message = text
	change.Kind = Broken
	if compatible {
		change.Kind = Extended
	}
	ok = true
end:
	return change, ok
}

// platformGone reports each symbol of a package that no longer builds for an
// operating system, but still does for another.
func (s *symbolComparer) platformGone(pkg packageKey, platform string) (changes []Change) {
	for key, old := range s.old {
		current, kept := s.new[key]
		if key.packageKey != pkg || !kept || old.Contract == nil || old.Parent != "" {
			continue
		}
		change := s.change(key, old, current)
		change.Kind = Broken
		change.Message = "removed for " + platform
		changes = append(changes, change)
	}
	return changes
}
