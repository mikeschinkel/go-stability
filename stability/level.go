//stability:spec v0.1

// Package stability reads the Contract: blocks in a Go module's doc comments
// and checks them against the Go Stability spec.
package stability

import (
	"slices"
)

// Level is a contract's stability level.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type Level string

// The six stability levels.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
const (
	// Contract: inherit
	Stable Level = "stable"
	// Contract: inherit
	Provisional Level = "provisional"
	// Contract: inherit
	Experimental Level = "experimental"
	// Contract: inherit
	Obsolete Level = "obsolete"
	// Contract: inherit
	Deprecated Level = "deprecated"
	// Contract: inherit
	Internal Level = "internal"
)

// Levels returns every stability level in the order the spec lists them.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func Levels() []Level {
	return []Level{Stable, Provisional, Experimental, Obsolete, Deprecated, Internal}
}

// ParseLevel returns s as a Level. Levels are lowercase.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func ParseLevel(s string) (level Level, err error) {
	if !slices.Contains(Levels(), Level(s)) {
		err = NewErr(ErrInvalidLevel, "level", s)
		goto end
	}
	level = Level(s)
end:
	return level, err
}

// NoticeMonths returns how many months of notice a symbol at this level gets
// between being deprecated and being removed.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (l Level) NoticeMonths() (months int) {
	switch l {
	case Stable, Obsolete:
		months = 18
	case Provisional:
		months = 6
	case Experimental, Internal, Deprecated:
		// No minimum: the contract's own RemoveAfter date is the promise.
	}
	return months
}
