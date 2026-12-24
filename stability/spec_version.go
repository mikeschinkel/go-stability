//stability:spec v0.1

package stability

import (
	"slices"
	"strings"
)

// SpecVersion is a version of the Go Stability spec, written vMAJOR.MINOR. It
// has no patch number, because a patch changes only the spec's wording.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type SpecVersion string

// SpecV0_1 is the first version of the spec.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
const SpecV0_1 SpecVersion = "v0.1"

// specWindow is how many of the spec's latest major versions the tool reads.
const specWindow = 3

// publishedSpecs is every version of the spec there has been, oldest first.
var publishedSpecs = []SpecVersion{SpecV0_1}

// SpecVersions returns every spec version this package can read, oldest first.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func SpecVersions() []SpecVersion {
	return SupportedSpecVersions(publishedSpecs)
}

// SupportedSpecVersions returns those of the published versions, given oldest
// first, that belong to the latest major version or the two before it. Before
// v1.0 every minor version counts as a major one.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func SupportedSpecVersions(published []SpecVersion) (supported []SpecVersion) {
	var majors []string
	var major string

	for i := len(published) - 1; i >= 0; i-- {
		major = published[i].major()
		if !slices.Contains(majors, major) {
			majors = append(majors, major)
		}
		if len(majors) > specWindow {
			break
		}
		supported = append(supported, published[i])
	}
	slices.Reverse(supported)
	return supported
}

// major returns the part of the version that changes when the spec breaks
// compatibility: "v0.1" for v0.1, and "v1" for v1.1.
func (v SpecVersion) major() (major string) {
	major, _, _ = strings.Cut(string(v), ".")
	if major == "v0" {
		major = string(v)
	}
	return major
}

// problem says why this package can't read the version, or is "".
func (v SpecVersion) problem() (message string) {
	switch {
	case slices.Contains(SpecVersions(), v):
		goto end
	case slices.Contains(publishedSpecs, v):
		message = "spec version " + string(v) + " is no longer supported"
	default:
		message = "unknown spec version " + quote(string(v))
	}
	message += "; this tool reads " + specNames()
end:
	return message
}

func newestSpec() SpecVersion {
	return publishedSpecs[len(publishedSpecs)-1]
}

func specNames() string {
	var names []string

	for _, version := range SpecVersions() {
		names = append(names, string(version))
	}
	return strings.Join(names, ", ")
}
