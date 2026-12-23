package stability

import (
	"go/build"
	"go/types"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mikeschinkel/go-dt"
	"golang.org/x/exp/apidiff"
	"golang.org/x/tools/go/packages"
)

// platforms are the ones compared when a module has files for only some of
// them.
var platforms = []string{"linux", "darwin", "windows"}

// compareTypes finds changes to what symbols are: their types, fields,
// methods and constant values.
func (s *symbolComparer) compareTypes(beforeDir, afterDir dt.DirPath) (changes []Change, err error) {
	var old, current map[packageKey]*types.Package
	var found []Change
	var chosen []string

	chosen = []string{""}
	if s.before.varies(beforeDir) || s.after.varies(afterDir) {
		chosen = platforms
	}
	for _, platform := range chosen {
		old, err = loadTypes(beforeDir, s.before.Module, platform)
		if err != nil {
			goto end
		}
		current, err = loadTypes(afterDir, s.after.Module, platform)
		if err != nil {
			goto end
		}
		found = append(found, s.diffPackages(old, current, platform)...)
	}
	for _, change := range found {
		if !slices.Contains(changes, change) {
			// The same change is usually found on every platform.
			changes = append(changes, change)
		}
	}
end:
	return changes, err
}

func (s *symbolComparer) diffPackages(old, current map[packageKey]*types.Package, platform string) (changes []Change) {
	for key, pkg := range old {
		if current[key] == nil {
			changes = append(changes, s.platformGone(key, platform)...)
			continue
		}
		for _, diff := range apidiff.Changes(pkg, current[key]).Changes {
			change, ok := s.typeChange(key, diff.Message, diff.Compatible)
			if ok {
				changes = append(changes, change)
			}
		}
	}
	return changes
}

// varies reports whether any file is left out on some platform.
func (x *Index) varies(dir dt.DirPath) (varies bool) {
	for file := range x.sources {
		count := 0
		for _, platform := range platforms {
			context := build.Default
			context.GOOS = platform
			full := filepath.Join(string(dir), filepath.FromSlash(string(file)))
			matched, err := context.MatchFile(filepath.Dir(full), filepath.Base(full))
			if err == nil && matched {
				count++
			}
		}
		varies = varies || (count > 0 && count < len(platforms))
	}
	return varies
}

// loadTypes type-checks every package of a module for a platform, or for the
// one gostab runs on when platform is empty.
func loadTypes(dir dt.DirPath, module, platform string) (loaded map[packageKey]*types.Package, err error) {
	var pkgs []*packages.Package

	config := &packages.Config{
		Mode: packages.NeedName | packages.NeedTypes | packages.NeedImports | packages.NeedModule,
		Dir:  string(dir),
		Env:  append(os.Environ(), "GOPROXY=off"),
	}
	if platform != "" {
		config.Env = append(config.Env, "GOOS="+platform)
	}
	pkgs, err = packages.Load(config, allPackages)
	if err != nil {
		err = NewErr(ErrTypeCheck, "dir", dir, err)
		goto end
	}
	loaded = map[packageKey]*types.Package{}
	for _, pkg := range pkgs {
		if len(pkg.Errors) > 0 {
			err = NewErr(ErrTypeCheck, "package", pkg.PkgPath, pkg.Errors[0])
			goto end
		}
		rel := path.Clean(strings.TrimPrefix(strings.TrimPrefix(pkg.PkgPath, module), "/"))
		loaded[packageKey{dir: rel, name: pkg.Name}] = pkg.Types
	}
end:
	return loaded, err
}
