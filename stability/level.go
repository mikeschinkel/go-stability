// Package stability reads the Contract: blocks in a Go module's doc comments
// and checks them against the Go Stability spec.
package stability

import (
	"slices"
)

// SpecVersion is the version of the Go Stability spec this package implements.
const SpecVersion = "0.1"

// Level is a contract's stability level.
type Level string

// The six stability levels.
const (
	Stable       Level = "stable"
	Provisional  Level = "provisional"
	Experimental Level = "experimental"
	Obsolete     Level = "obsolete"
	Deprecated   Level = "deprecated"
	Internal     Level = "internal"
)

// Levels returns every stability level in the order the spec lists them.
func Levels() []Level {
	return []Level{Stable, Provisional, Experimental, Obsolete, Deprecated, Internal}
}

// ParseLevel returns s as a Level. Levels are lowercase.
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
