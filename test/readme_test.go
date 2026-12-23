package test

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

var goBlockRegex = regexp.MustCompile("(?s)(?:```go\n|<code class=\"language-go\">)(.*?)(?:```|</code>)")

// TestReadmeExamples checks every contract example in the spec, so the spec
// and the tool can't disagree.
func TestReadmeExamples(t *testing.T) {
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, m := range goBlockRegex.FindAllStringSubmatch(string(readme), -1) {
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
		got := check(t, load(t, map[string]string{"example.go": src}))
		if len(got) > 0 {
			t.Errorf("%s\nin example:\n%s", strings.Join(got, "\n"), src)
		}
	}
	if checked < 10 {
		t.Errorf("checked %d examples; the pattern no longer finds them", checked)
	}
}
