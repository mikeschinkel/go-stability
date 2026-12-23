package stability

// checkParents reports each member whose level promises more than its type's.
// A const, var or type group only groups things in the source, so it is not a
// parent here.
func (p *Package) checkParents() (problems []Problem) {
	levels := map[string]Level{}
	for _, sym := range p.Symbols {
		if sym.Contract != nil {
			levels[sym.Name] = sym.Contract.Stability
		}
	}
	for _, sym := range p.Symbols {
		if sym.Contract == nil || !sym.Contract.Stability.promisesMore(levels[sym.Parent]) {
			continue
		}
		problems = append(problems, moreStable(Problem{File: sym.File, Line: sym.Line, Symbol: sym.Name},
			sym.Contract.Stability, sym.Parent, levels[sym.Parent]))
	}
	return problems
}

func moreStable(at Problem, level Level, parent string, parentLevel Level) Problem {
	at.Kind = MoreStableThanParent
	at.Message = string(level) + " promises more than " + parent + ", which is " + string(parentLevel)
	return at
}

// promisesMore reports whether a member at level l promises more than a parent
// at level parent can keep. A deprecated member never does: it is on its way
// out whatever its parent promises.
func (l Level) promisesMore(parent Level) bool {
	return l != "" && parent != "" && l != Deprecated && l.rank() > parent.rank()
}

// rank orders the levels by how much they promise.
func (l Level) rank() (rank int) {
	switch l {
	case Internal:
		rank = 0
	case Experimental, Deprecated:
		rank = 1
	case Provisional:
		rank = 2
	case Stable, Obsolete:
		rank = 3
	}
	return rank
}
