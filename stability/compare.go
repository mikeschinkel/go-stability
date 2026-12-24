//stability:spec v0.1

package stability

import (
	"github.com/mikeschinkel/go-dt"
)

// CompareArgs says what Compare compares.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type CompareArgs struct {
	// Dir is the module's root, in a git repository.
	//
	// Contract: inherit
	Dir dt.DirPath
	// From is the earlier release. When it is empty, Compare takes the newest
	// one before To.
	//
	// Contract: inherit
	From dt.Version
	// To is the version about to be released. When it is empty, Compare allows
	// what a minor release may change.
	//
	// Contract: inherit
	To dt.Version
	// Today is the day of the release, which removals are checked against.
	//
	// Contract: inherit
	Today Date
	// TextFunctions is the same as for Load.
	//
	// Contract: inherit
	TextFunctions []string
}

// Comparison is what changed since an earlier release.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type Comparison struct {
	// From is nil when the module has no earlier release.
	//
	// Contract: inherit
	From *Release `json:"from"`
	// Contract: inherit
	To dt.Version `json:"to,omitempty"`
	// Contracts is how many contracts the earlier release had.
	//
	// Contract: inherit
	Contracts int `json:"contracts"`
	// Needs is the smallest release that may hold every change. It is empty
	// when nothing with a contract changed.
	//
	// Contract: inherit
	Needs Bump `json:"needs,omitempty"`
	// Contract: inherit
	Changes []Change `json:"changes"`
	// Contract: inherit
	Problems []Problem `json:"problems"`
}

// Compare finds what changed in a module since an earlier release, and the
// changes that break a contract that release made. It reads that release from
// the module's git tags. It never uses the network, so the modules that either
// version requires must be in the module cache or a vendor directory.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func Compare(args CompareArgs) (c Comparison, err error) {
	var before, after *Index
	var repo repository
	var from dt.Version
	var release Release
	var temp, dir dt.DirPath
	var j judge

	c = Comparison{To: args.To, Changes: []Change{}, Problems: []Problem{}}
	after, err = Load(LoadArgs{Dir: args.Dir, TextFunctions: args.TextFunctions})
	if err != nil {
		goto end
	}
	repo, err = openRepository(args.Dir, after.Module)
	if err != nil {
		goto end
	}
	from = args.From
	if from == "" {
		from = repo.latestBefore(args.To)
	}
	if from == "" {
		// This will be the first release.
		goto end
	}
	if args.To != "" && !versionBefore(from, args.To) {
		err = NewErr(ErrInvalidVersion, "from", from, "to", args.To)
		goto end
	}
	release, err = repo.release(from)
	if err != nil {
		goto end
	}
	c.From = &release
	temp, dir, err = repo.checkout(from)
	if err != nil {
		goto end
	}
	before, err = Load(LoadArgs{Dir: dir, TextFunctions: args.TextFunctions})
	if err != nil {
		goto end
	}
	c.Contracts = before.countContracts()
	c.Changes, err = compareIndexes(before, after, dir, args.Dir)
	if err != nil {
		goto end
	}
	j = judge{from: release, to: args.To, bump: Minor, today: args.Today, releases: repo.releases}
	switch {
	case args.To != "":
		j.bump = bumpBetween(from, args.To)
	case before.Module != after.Module:
		// A new module path is a new major version.
		j.bump = Major
	}
	for i := range c.Changes {
		c.Problems = append(c.Problems, j.judge(&c.Changes[i])...)
		c.Needs = largerBump(c.Needs, c.Changes[i].Needs)
	}
	sortProblems(c.Problems)
end:
	if temp != "" {
		err = CombineErrs([]error{err, temp.RemoveAll()})
	}
	if err != nil {
		err = WithErr(err, ErrCompare, "dir", args.Dir)
	}
	return c, err
}

func compareIndexes(before, after *Index, beforeDir, afterDir dt.DirPath) (changes []Change, err error) {
	var typeChanges []Change

	symbols := newSymbolComparer(before, after)
	changes = symbols.compare()
	if before.hasGoContracts() {
		typeChanges, err = symbols.compareTypes(beforeDir, afterDir)
	}
	if err != nil {
		goto end
	}
	changes = append(changes, typeChanges...)
	changes = append(changes, compareEntries(before, after)...)
	sortChanges(changes)
end:
	return append([]Change{}, changes...), err
}

func (x *Index) hasGoContracts() (found bool) {
	for _, pkg := range x.Packages {
		for _, sym := range pkg.Symbols {
			found = found || sym.Contract != nil
		}
	}
	return found
}

func (x *Index) countContracts() (count int) {
	for _, pkg := range x.Packages {
		for _, sym := range pkg.Symbols {
			if sym.Contract != nil {
				count++
			}
		}
	}
	if x.Contracts != nil {
		count += len(x.Contracts.Entries)
	}
	return count
}
