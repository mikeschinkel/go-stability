//stability:spec v0.1

package stabcmds

import (
	"path/filepath"
	"strconv"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/stability"
)

// ChangelogArgs is what Changelog needs.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type ChangelogArgs struct {
	// Contract: inherit
	Dir dt.DirPath
	// Contract: inherit
	Config *Config
	// Contract: inherit
	From string // The earlier version, or empty for the latest release.
	// Contract: inherit
	Release string // The version to be released, if it is known.
	// Contract: inherit
	Write bool
	// Contract: inherit
	Writer cliutil.Writer
}

// Changelog prints each change since an earlier release that the changelog
// doesn't name, and returns ErrProblemsFound if there are any. With Write it
// adds a draft of each entry instead.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func Changelog(args ChangelogArgs) (err error) {
	var result stability.Comparison
	var data []byte
	var check stability.ChangelogCheck

	path := dt.FilepathJoin(args.Dir, stability.ChangelogPath)
	result, err = compareReleases(args.Dir, args.Config, args.From, args.Release)
	if err != nil {
		goto end
	}
	data, err = readIfExists(path)
	if err != nil {
		goto end
	}
	check = result.CheckChangelog(data, today())
	if args.Write && check.Entries > 0 {
		err = path.WriteFile(check.Content, 0o644)
		if err != nil {
			err = NewErr(ErrWriteDraft, "file", path, err)
			goto end
		}
		args.Writer.Printf("added %s to %s; edit them to say what a reader needs to know\n", countedEntries(check.Entries), path)
		// What is left is for a person to fix.
		check = result.CheckChangelog(check.Content, today())
	}
	for i := range check.Problems {
		check.Problems[i].File = dt.RelFilepath(filepath.Join(string(args.Dir), string(check.Problems[i].File)))
	}
	err = printProblems(args.Writer.Writer(), check.Problems)
	if err != nil {
		goto end
	}
	if len(check.Problems) > 0 {
		err = NewErr(ErrProblemsFound, "count", len(check.Problems))
		goto end
	}
	args.Writer.Printf("ok: the changelog names every change\n")
end:
	return err
}

func countedEntries(count int) (text string) {
	text = "1 entry"
	if count != 1 {
		text = strconv.Itoa(count) + " entries"
	}
	return text
}

func readIfExists(path dt.Filepath) (data []byte, err error) {
	var exists bool

	exists, err = path.Exists()
	if err != nil || !exists {
		goto end
	}
	data, err = path.ReadFile()
end:
	return data, err
}
