package stability

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path"
	"slices"
	"strings"

	"github.com/mikeschinkel/go-dt"
	"golang.org/x/mod/semver"
)

// repository is the git repository that holds a module.
type repository struct {
	dir       dt.DirPath // The module.
	root      dt.DirPath
	subdir    string // The module's directory in the repository, with a slash after it.
	tagPrefix string
	releases  []dt.Version // Sorted from the first.
}

// openRepository finds the module's repository and its releases. Nothing it
// or its methods do changes the repository or uses the network.
func openRepository(dir dt.DirPath, module string) (repo repository, err error) {
	var output, shallow string

	repo.dir = dir
	output, err = repo.git(nil, "rev-parse", "--show-toplevel")
	if err != nil {
		goto end
	}
	repo.root = dt.DirPath(output)
	repo.subdir, err = repo.git(nil, "rev-parse", "--show-prefix")
	if err != nil {
		goto end
	}
	repo.tagPrefix = tagPrefix(repo.subdir, module)
	output, err = repo.git(nil, "tag", "--merged", "HEAD", "--list", repo.tagPrefix+"v*")
	if err != nil {
		goto end
	}
	for _, tag := range strings.Fields(output) {
		version := strings.TrimPrefix(tag, repo.tagPrefix)
		if versionRegex.MatchString(version) {
			repo.releases = append(repo.releases, dt.Version(version))
		}
	}
	slices.SortFunc(repo.releases, func(a, b dt.Version) int { return semver.Compare(string(a), string(b)) })
	shallow, err = repo.git(nil, "rev-parse", "--is-shallow-repository")
	if err == nil && shallow == "true" {
		// Releases could be missing, so the answer could be wrong.
		err = NewErr(ErrShallowClone)
	}
end:
	return repo, err
}

// tagPrefix returns what comes before the version in the module's tags. A
// module in a subdirectory has its path there, without a major version suffix.
func tagPrefix(subdir, module string) (prefix string) {
	prefix = strings.TrimSuffix(subdir, "/")
	if majorSuffixRegex.MatchString(path.Base(module)) && path.Base(prefix) == path.Base(module) {
		prefix = strings.TrimSuffix(strings.TrimSuffix(prefix, path.Base(module)), "/")
	}
	if prefix != "" {
		prefix += "/"
	}
	return prefix
}

// release returns a release and its date, which is that of its commit.
func (r repository) release(version dt.Version) (release Release, err error) {
	var date string

	if !slices.Contains(r.releases, version) {
		err = NewErr(ErrNoSuchRelease, "tag", r.tag(version))
		goto end
	}
	date, err = r.git([]string{"TZ=UTC"}, "log", "-1", "--date=format-local:%Y-%m-%d", "--format=%cd", "refs/tags/"+r.tag(version))
	if err != nil {
		goto end
	}
	release = Release{Version: version, Date: Date(date)}
end:
	return release, err
}

func (r repository) tag(version dt.Version) string {
	return r.tagPrefix + string(version)
}

// latestBefore returns the newest release earlier than version, or the newest
// of all when version is empty. It is empty when there is none.
func (r repository) latestBefore(version dt.Version) (latest dt.Version) {
	for _, release := range r.releases {
		if version == "" || versionBefore(release, version) {
			latest = release
		}
	}
	return latest
}

// checkout writes the repository as it was at a release into a new temporary
// directory, and returns that directory and the module's inside it.
func (r repository) checkout(version dt.Version) (temp, dir dt.DirPath, err error) {
	var name string
	var env []string

	name, err = os.MkdirTemp("", "gostab-")
	if err != nil {
		err = NewErr(dt.ErrFileSystem, err)
		goto end
	}
	temp = dt.DirPath(name)
	// An index of its own keeps the repository's untouched.
	env = []string{"GIT_INDEX_FILE=" + string(dt.FilepathJoin(temp, dt.RelFilepath("index")))}
	r.dir = r.root
	_, err = r.git(env, "read-tree", "refs/tags/"+r.tag(version))
	if err != nil {
		goto end
	}
	_, err = r.git(env, "checkout-index", "--all", "--prefix="+string(temp)+"/tree/")
	if err != nil {
		goto end
	}
	dir = dt.DirPath(path.Join(string(temp), "tree", r.subdir))
end:
	return temp, dir, err
}

func (r repository) git(env []string, args ...string) (output string, err error) {
	var stdout, stderr bytes.Buffer

	cmd := exec.Command("git", args...)
	cmd.Dir = string(r.dir)
	// A partial clone must not fetch what it lacks.
	cmd.Env = append(append(os.Environ(), "GIT_NO_LAZY_FETCH=1"), env...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	if err != nil {
		err = NewErr(ErrGit, "command", "git "+strings.Join(args, " "), errors.New(strings.TrimSpace(stderr.String()+" "+err.Error())))
		goto end
	}
	output = strings.TrimSpace(stdout.String())
end:
	return output, err
}
