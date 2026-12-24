//stability:spec v0.1

package stability

// StatusArgs holds the options for Status.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type StatusArgs struct {
	// Require lists the packages to count, in the form LintArgs.Require takes.
	//
	// Contract: inherit
	Require []string
}

// Status counts how far a module has got with its contracts.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type Status struct {
	// Contract: inherit
	Files FileStatus `json:"files"`
	// Contract: inherit
	Symbols SymbolStatus `json:"symbols"`
	// Contracts is nil when the module has no contracts file.
	//
	// Contract: inherit
	Contracts *EntryStatus `json:"contracts,omitempty"`
}

// EntryStatus counts what a contracts file covers, members included.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type EntryStatus struct {
	// Contract: inherit
	Total int `json:"total"`
	// Levels counts the entries at each level, inherited contracts included.
	//
	// Contract: inherit
	Levels map[Level]int `json:"levels"`
	// Invalid counts entries with no valid level.
	//
	// Contract: inherit
	Invalid int `json:"invalid"`
}

// FileStatus counts the files that export a symbol.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type FileStatus struct {
	// Contract: inherit
	Total int `json:"total"`
	// SpecVersions counts the files on each version of the spec, so that an
	// upgrade made a few files at a time can be followed.
	//
	// Contract: inherit
	SpecVersions map[SpecVersion]int `json:"spec_versions"`
	// NoContracts counts files marked //stability:none.
	//
	// Contract: inherit
	NoContracts int `json:"no_contracts"`
	// Undecided counts files with no spec version this package can read and no
	// //stability:none.
	//
	// Contract: inherit
	Undecided int `json:"undecided"`
}

// SymbolStatus counts exported symbols.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type SymbolStatus struct {
	// Contract: inherit
	Total int `json:"total"`
	// Levels counts the symbols at each level, inherited contracts included.
	//
	// Contract: inherit
	Levels map[Level]int `json:"levels"`
	// NoContracts counts symbols in files marked //stability:none.
	//
	// Contract: inherit
	NoContracts int `json:"no_contracts"`
	// Missing counts symbols in other files with no valid level.
	//
	// Contract: inherit
	Missing int `json:"missing"`
}

// Status counts files and symbols in the packages Lint would require
// contracts in.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (x *Index) Status(args StatusArgs) (status Status, err error) {
	var packages []Package

	status.Files.SpecVersions = map[SpecVersion]int{}
	status.Symbols.Levels = map[Level]int{}
	packages, err = x.match(args.Require)
	if err != nil {
		goto end
	}
	for _, pkg := range packages {
		for _, file := range pkg.Files {
			status.add(file, pkg.fileSymbols(file.Path))
		}
	}
	if x.Contracts != nil {
		status.Contracts = x.Contracts.status()
	}
end:
	return status, err
}

func (s *Status) add(file File, symbols []Symbol) {
	if len(symbols) == 0 {
		goto end
	}
	s.Files.Total++
	switch {
	case file.NoContracts:
		s.Files.NoContracts++
	case file.SpecVersion != "":
		s.Files.SpecVersions[file.SpecVersion]++
	default:
		s.Files.Undecided++
	}
	for _, sym := range symbols {
		s.Symbols.add(file, sym)
	}
end:
	return
}

func (s *SymbolStatus) add(file File, sym Symbol) {
	s.Total++
	switch {
	case sym.Contract != nil && sym.Contract.Stability != "":
		s.Levels[sym.Contract.Stability]++
	case file.NoContracts:
		s.NoContracts++
	default:
		s.Missing++
	}
}

func (f *ContractsFile) status() *EntryStatus {
	status := &EntryStatus{Total: len(f.Entries), Levels: map[Level]int{}}
	for _, entry := range f.Entries {
		if entry.Contract == nil || entry.Contract.Stability == "" {
			status.Invalid++
			continue
		}
		status.Levels[entry.Contract.Stability]++
	}
	return status
}
