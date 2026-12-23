package stability

import (
	"errors"
)

// Sentinel errors returned by this package.
var (
	// ErrLoadIndex means a module could not be read into an Index.
	ErrLoadIndex = errors.New("cannot load contract index")
	// ErrNoGoMod means a directory is not the root of a Go module.
	ErrNoGoMod = errors.New("no go.mod with a module line")
	// ErrParseGoFile means a Go source file has a syntax error.
	ErrParseGoFile = errors.New("cannot parse Go file")
	// ErrNoPackageMatch means a package pattern matches nothing in the module.
	ErrNoPackageMatch = errors.New("pattern matches no package")

	// ErrInvalidJSON means a file is not one valid JSON value.
	ErrInvalidJSON = errors.New("invalid JSON")
	// ErrInvalidCover means a kind to cover is not in the spec.
	ErrInvalidCover = errors.New("cannot cover this kind")
	// ErrCompare means two versions of a module could not be compared.
	ErrCompare = errors.New("cannot compare releases")
	// ErrGit means a git command failed.
	ErrGit = errors.New("git failed")
	// ErrShallowClone means the clone may lack earlier releases.
	ErrShallowClone = errors.New("the clone is shallow, so releases may be missing; fetch the full history and its tags")
	// ErrNoSuchRelease means no tag before HEAD names the version.
	ErrNoSuchRelease = errors.New("no such release")
	// ErrTypeCheck means a version of the module doesn't build without the
	// network.
	ErrTypeCheck = errors.New("cannot type-check packages")
	// ErrDraft means contracts can't be drafted until a file is fixed.
	ErrDraft = errors.New("cannot draft contracts")
	// ErrInvalidTextFunction means a text function is written wrongly.
	ErrInvalidTextFunction = errors.New("invalid text function")

	// ErrInvalidLevel means a value is not one of the six stability levels.
	ErrInvalidLevel = errors.New("unknown stability level")
	// ErrInvalidDate means a value is not a real date written YYYY-MM-DD.
	ErrInvalidDate = errors.New("invalid date")
	// ErrInvalidVersion means a value is not written vMAJOR.MINOR.PATCH.
	ErrInvalidVersion = errors.New("invalid version")
	// ErrInvalidRelease means a value is not written vX.Y.Z (YYYY-MM-DD).
	ErrInvalidRelease = errors.New("invalid release")
)
