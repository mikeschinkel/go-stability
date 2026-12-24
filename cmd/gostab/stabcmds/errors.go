//stability:spec v0.1

package stabcmds

import (
	"errors"
)

// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
var (
	// ErrInvalidDir means --dir can't be used as a directory.
	//
	// Contract: inherit
	ErrInvalidDir = errors.New("invalid module directory")
	// ErrProblemsFound means lint or compare found at least one problem.
	//
	// Contract: inherit
	ErrProblemsFound = errors.New("contract problems found")
	// ErrInvalidVersionFlag means a flag needs a version like v1.2.3.
	//
	// Contract: inherit
	ErrInvalidVersionFlag = errors.New("invalid version")
	// ErrInvalidSince means --since is missing or is not a version.
	//
	// Contract: inherit
	ErrInvalidSince = errors.New("invalid --since")
	// ErrWriteDraft means a drafted file could not be saved.
	//
	// Contract: inherit
	ErrWriteDraft = errors.New("cannot save drafted contracts")
	// ErrWriteOutput means a command's output could not be written.
	//
	// Contract: inherit
	ErrWriteOutput = errors.New("cannot write output")
	// ErrInvalidConfig means the module's config file has a bad value.
	//
	// Contract: inherit
	ErrInvalidConfig = errors.New("invalid config")
)
