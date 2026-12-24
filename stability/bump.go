//stability:spec v0.1

package stability

import (
	"strconv"
	"strings"

	"github.com/mikeschinkel/go-dt"
	"golang.org/x/mod/semver"
)

// Bump is the part of a version that a release raises.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type Bump string

// The bumps, from least to most.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
const (
	// Contract: inherit
	Patch Bump = "patch"
	// Contract: inherit
	Minor Bump = "minor"
	// Contract: inherit
	Major Bump = "major"
)

func (b Bump) rank() (rank int) {
	switch b {
	case Patch:
		rank = 1
	case Minor:
		rank = 2
	case Major:
		rank = 3
	}
	return rank
}

func largerBump(a, b Bump) Bump {
	if a.rank() < b.rank() {
		a = b
	}
	return a
}

// bumpBetween returns the part of the version that differs first.
func bumpBetween(from, to dt.Version) (bump Bump) {
	bump = Patch
	switch {
	case semver.Major(string(from)) != semver.Major(string(to)):
		bump = Major
	case semver.MajorMinor(string(from)) != semver.MajorMinor(string(to)):
		bump = Minor
	}
	return bump
}

// next returns the first version that raises this part of from.
func (b Bump) next(from dt.Version) dt.Version {
	var numbers [3]int

	for i, part := range strings.SplitN(strings.TrimPrefix(string(from), "v"), ".", 3) {
		numbers[i], _ = strconv.Atoi(part)
	}
	raised := max(0, 3-b.rank())
	numbers[raised]++
	for i := raised + 1; i < len(numbers); i++ {
		numbers[i] = 0
	}
	return dt.Version("v" + strconv.Itoa(numbers[0]) + "." + strconv.Itoa(numbers[1]) + "." + strconv.Itoa(numbers[2]))
}

// isUnstable reports whether the version is v0, where a minor release may
// break things.
func isUnstable(version dt.Version) bool {
	return semver.Major(string(version)) == "v0"
}
