package gostability

import (
	"errors"
)

var (
	// ErrInvalidDir means --dir can't be used as a directory.
	ErrInvalidDir = errors.New("invalid module directory")
	// ErrProblemsFound means check found at least one problem.
	ErrProblemsFound = errors.New("contract problems found")
	// ErrWriteOutput means a command's output could not be written.
	ErrWriteOutput = errors.New("cannot write output")
	// ErrInvalidConfig means the module's config file has a bad value.
	ErrInvalidConfig = errors.New("invalid config")
)
