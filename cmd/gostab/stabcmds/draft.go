//stability:spec v0.1

package stabcmds

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/stability"
)

// DraftArgs is what Draft needs.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type DraftArgs struct {
	// Contract: inherit
	Dir dt.DirPath
	// Contract: inherit
	Require []string
	// Contract: inherit
	Config *Config
	// Since is a version, with or without its date: v1.2.0 (2024-01-15).
	//
	// Contract: inherit
	Since string
	// Contract: inherit
	Write bool
	// Contract: inherit
	Writer cliutil.Writer
}

// Draft prints which files need contracts, and with Write adds them.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func Draft(args DraftArgs) (err error) {
	var index *stability.Index
	var since stability.Release
	var draft stability.Draft
	var total int

	since, err = parseSince(args.Since)
	if err != nil {
		goto end
	}
	index, err = stability.Load(stability.LoadArgs{Dir: args.Dir, TextFunctions: args.Config.TextFunctions})
	if err != nil {
		goto end
	}
	draft, err = index.Draft(stability.DraftArgs{Require: args.Require, Cover: args.Config.Cover, Since: since})
	if err != nil {
		goto end
	}
	for _, file := range draft.Files {
		total += file.Contracts
		if args.Write {
			err = writeDraft(args.Dir, file)
		}
		if err != nil {
			goto end
		}
		args.Writer.Printf("%s: %d\n", filepath.Join(string(args.Dir), string(file.Path)), file.Contracts)
	}
	for _, skip := range draft.Skipped {
		skip.File = dt.RelFilepath(filepath.Join(string(args.Dir), string(skip.File)))
		args.Writer.Errorf("skipped: %s\n", skip.String())
	}
	if args.Write {
		args.Writer.Printf("added %s to %s\n", counted(total, "contract"), counted(len(draft.Files), "file"))
		goto end
	}
	args.Writer.Printf("would add %s to %s; run again with --write to add them\n", counted(total, "contract"), counted(len(draft.Files), "file"))
end:
	return err
}

// counted returns a count with its noun, such as "2 files".
func counted(count int, noun string) (text string) {
	text = strconv.Itoa(count) + " " + noun
	if count != 1 {
		text += "s"
	}
	return text
}

// parseSince reads a version, and takes today as its date if it has none.
func parseSince(text string) (since stability.Release, err error) {
	if text == "" {
		err = NewErr(ErrInvalidSince, "reason", "name the release the contracts start in, such as --since v0.2.0")
		goto end
	}
	if !strings.Contains(text, " ") {
		text += " (" + string(today()) + ")"
	}
	since, err = stability.ParseRelease(text)
	if err != nil {
		err = NewErr(ErrInvalidSince, err)
	}
end:
	return since, err
}

func writeDraft(dir dt.DirPath, file stability.DraftFile) (err error) {
	path := dt.FilepathJoin(dir, file.Path)
	err = path.Dir().MkdirAll(0o755)
	if err != nil {
		goto end
	}
	err = path.WriteFile(file.Content, 0o644)
end:
	if err != nil {
		err = NewErr(ErrWriteDraft, "file", file.Path, err)
	}
	return err
}
