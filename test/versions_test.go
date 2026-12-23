package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var specTagRegex = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// TestPublishedVersionsNeverChange fails if a published version of the spec
// differs from the file its tag holds. A correction needs a new version.
func TestPublishedVersionsNeverChange(t *testing.T) {
	_, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git is not installed")
	}
	_, err = os.Stat("../.git")
	if err != nil {
		t.Skip("not a git checkout")
	}
	for _, problem := range changedVersions(t, "..") {
		t.Error(problem)
	}
}

// changedVersions compares versions/<tag>.md with the same file at each tag of
// the spec. Tags of the modules, such as stability/v0.1.0, are not the spec's.
func changedVersions(t *testing.T, repo string) (problems []string) {
	t.Helper()
	for _, tag := range strings.Fields(git(t, repo, "tag", "--list")) {
		if !specTagRegex.MatchString(tag) {
			continue
		}
		name := "versions/" + tag + ".md"
		if git(t, repo, "ls-tree", "--name-only", tag, "--", name) == "" {
			problems = append(problems, "tag "+tag+" does not hold "+name)
			continue
		}
		published := git(t, repo, "show", tag+":"+name)
		current, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(name)))
		switch {
		case err != nil:
			problems = append(problems, name+" is published, so it can't be removed")
		case strings.ReplaceAll(string(current), "\r\n", "\n") != published:
			problems = append(problems, name+" is published, so it can't change; publish a new version")
		}
	}
	return problems
}

func git(t *testing.T, repo string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return string(out)
}

func TestChangedVersions(t *testing.T) {
	repo := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		err := os.WriteFile(filepath.Join(repo, "versions", name), []byte(text), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}
	err := os.Mkdir(filepath.Join(repo, "versions"), 0o755)
	if err != nil {
		t.Fatal(err)
	}
	git(t, repo, "init", "--quiet")
	write("v0.1.0.md", "one\n")
	write("v0.1.1.md", "two\n")
	git(t, repo, "add", ".")
	git(t, repo, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "Publish")
	for _, tag := range []string{"v0.1.0", "v0.1.1", "v0.2.0", "stability/v0.1.0"} {
		git(t, repo, "-c", "tag.gpgsign=false", "tag", tag)
	}

	noFile := "tag v0.2.0 does not hold versions/v0.2.0.md"
	assertLines(t, changedVersions(t, repo), []string{noFile})

	write("v0.1.0.md", "one, corrected\n")
	err = os.Remove(filepath.Join(repo, "versions", "v0.1.1.md"))
	if err != nil {
		t.Fatal(err)
	}
	got := changedVersions(t, repo)
	slices.Sort(got)
	assertLines(t, got, []string{
		noFile,
		"versions/v0.1.0.md is published, so it can't change; publish a new version",
		"versions/v0.1.1.md is published, so it can't be removed",
	})
}
