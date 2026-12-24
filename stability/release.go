//stability:spec v0.1

package stability

import (
	"regexp"
	"strings"
	"time"

	"github.com/mikeschinkel/go-dt"
	"golang.org/x/mod/semver"
)

const dateLayout = "2006-01-02"

var (
	versionRegex = regexp.MustCompile(`^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$`)
	releaseRegex = regexp.MustCompile(`^(\S+) \((\S+)\)$`)
)

// Date is a calendar date written YYYY-MM-DD.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type Date string

// ParseDate returns s as a Date if it is a real date written YYYY-MM-DD.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func ParseDate(s string) (date Date, err error) {
	_, err = time.Parse(dateLayout, s)
	if err != nil {
		err = NewErr(ErrInvalidDate, "date", s, err)
		goto end
	}
	date = Date(s)
end:
	return date, err
}

// Before reports whether d is earlier than other.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (d Date) Before(other Date) bool {
	return d < other
}

// AddMonths returns the same day of the month n months later, or that month's
// last day when it is shorter: 2024-08-31 plus 6 months is 2025-02-28.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (d Date) AddMonths(n int) (date Date, err error) {
	var t, first, last time.Time

	t, err = time.Parse(dateLayout, string(d))
	if err != nil {
		err = NewErr(ErrInvalidDate, "date", d, err)
		goto end
	}
	first = time.Date(t.Year(), t.Month()+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	last = first.AddDate(0, 1, -1)
	date = Date(first.AddDate(0, 0, min(t.Day(), last.Day())-1).Format(dateLayout))
end:
	return date, err
}

// ParseVersion returns s as a version if it is written vMAJOR.MINOR.PATCH.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func ParseVersion(s string) (version dt.Version, err error) {
	if !versionRegex.MatchString(s) {
		err = NewErr(ErrInvalidVersion, "version", s)
		goto end
	}
	version = dt.Version(s)
end:
	return version, err
}

// Release is a version and the date it was released, written
// vX.Y.Z (YYYY-MM-DD).
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type Release struct {
	// Contract: inherit
	Version dt.Version `json:"version"`
	// Contract: inherit
	Date Date `json:"date"`
}

// ParseRelease returns s as a Release.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func ParseRelease(s string) (release Release, err error) {
	var parts []string
	var version dt.Version
	var date Date

	parts = releaseRegex.FindStringSubmatch(s)
	if parts == nil {
		err = NewErr(ErrInvalidRelease, "release", s)
		goto end
	}
	version, err = ParseVersion(parts[1])
	if err != nil {
		goto end
	}
	date, err = ParseDate(parts[2])
	if err != nil {
		goto end
	}
	release = Release{Version: version, Date: date}
end:
	return release, err
}

// String returns the release as a contract writes it.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (r Release) String() string {
	return strings.Join([]string{string(r.Version), " (", string(r.Date), ")"}, "")
}

// Before reports whether r's version or date is earlier than other's.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (r Release) Before(other Release) bool {
	return r.Date.Before(other.Date) || versionBefore(r.Version, other.Version)
}

func versionBefore(a, b dt.Version) bool {
	return semver.Compare(string(a), string(b)) < 0
}
