package test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var goBlockRegex = regexp.MustCompile("(?s)(?:```go\n|<code class=\"language-go\">)(.*?)(?:```|</code>)")

// TestDocumentExamples lints every contract example in the README and in the
// spec, so the documents and the tool can't disagree. A published spec shows
// examples in the version it defines, so only the draft is read.
func TestDocumentExamples(t *testing.T) {
	for file, least := range map[string]int{"README.md": 5, "versions/draft.md": 8} {
		t.Run(file, func(t *testing.T) {
			text, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(file)))
			if err != nil {
				t.Fatal(err)
			}
			checked := lintExamples(t, string(text))
			if checked < least {
				t.Errorf("checked %d examples; the pattern no longer finds them", checked)
			}
		})
	}
}

func lintExamples(t *testing.T, text string) (checked int) {
	t.Helper()
	for _, m := range goBlockRegex.FindAllStringSubmatch(text, -1) {
		src := m[1]
		// The format specification shows placeholders, and a block with no
		// declaration shows only the comment.
		if !strings.Contains(src, "// Contract:") || strings.Contains(src, "<level>") {
			continue
		}
		if !strings.Contains(src, "\npackage ") && !strings.HasPrefix(src, "package ") {
			src = "package example\n\n" + src
		}
		// The examples leave out the file's spec version, which the spec says.
		if !strings.Contains(src, "//stability:spec") {
			src = "//stability:spec v0.1\n\n" + src
		}
		checked++
		got := lint(t, load(t, map[string]string{"example.go": src}))
		if len(got) > 0 {
			t.Errorf("%s\nin example:\n%s", strings.Join(got, "\n"), src)
		}
	}
	return checked
}
