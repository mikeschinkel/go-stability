package stabcmds

import (
	"errors"
)

var (
	// ErrInvalidDir means --dir can't be used as a directory.
	ErrInvalidDir = errors.New("invalid module directory")
	// ErrProblemsFound means lint or compare found at least one problem.
	ErrProblemsFound = errors.New("contract problems found")
	// ErrInvalidVersionFlag means a flag needs a version like v1.2.3.
	ErrInvalidVersionFlag = errors.New("invalid version")
	// ErrInvalidSince means --since is missing or is not a version.
	ErrInvalidSince = errors.New("invalid --since")
	// ErrWriteDraft means a drafted file could not be saved.
	ErrWriteDraft = errors.New("cannot save drafted contracts")
	// ErrWriteOutput means a command's output could not be written.
	ErrWriteOutput = errors.New("cannot write output")
	// ErrInvalidConfig means the module's config file has a bad value.
	ErrInvalidConfig = errors.New("invalid config")
)
