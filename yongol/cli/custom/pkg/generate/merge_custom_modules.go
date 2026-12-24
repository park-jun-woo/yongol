//ff:func feature=generate type=generator control=iteration dimension=2
//ff:what mergeCustomModules — 각 앱의 custom/go.mod 의존성과 로컬 모듈 경로를 백엔드에 보존한다
package generate

import (
	"fmt"
	"go/version"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/yongol"
	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
)

func mergeCustomModules(project *yongol.Fullstack, backend string) error {
	target := filepath.Join(backend, "go.mod")
	data, err := os.ReadFile(target)
	if err != nil {
		return err
	}
	dst, err := modfile.Parse(target, data, nil)
	if err != nil {
		return err
	}
	defaults, err := takeDefaultModules(dst)
	if err != nil {
		return err
	}
	baseDir, err := filepath.Abs(backend)
	if err != nil {
		return err
	}
	pins := map[string]string{}
	local := map[string]string{}
	for _, r := range dst.Require {
		pins[r.Mod.Path] = r.Mod.Version
	}
	for _, r := range dst.Replace {
		local[r.Old.Path] = r.New.Path
	}
	protected := func(path string) bool {
		return pins[path] != "" || local[path] != "" || strings.HasPrefix(path, "github.com/tangine/")
	}
	sums := map[string]string{}
	required := map[string]string{}
	replaced := map[module.Version]module.Version{}
	roots := []string{project.SpecsDir}
	if base := project.Manifest.Manifest.Extends; base != "" {
		roots = append(roots, filepath.Join(project.SpecsDir, base))
	}
	for _, root := range roots {
		for _, app := range slices.Sorted(maps.Keys(project.Apps)) {
			file := filepath.Join(root, app, "custom", "go.mod")
			st, err := os.Lstat(file)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return err
			}
			if !st.Mode().IsRegular() {
				return fmt.Errorf("invalid custom module file %s", file)
			}
			b, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			src, err := modfile.Parse(file, b, nil)
			if err != nil {
				return err
			}
			if src.Toolchain != nil || (src.Go != nil && (dst.Go == nil || version.Compare("go"+src.Go.Version, "go"+dst.Go.Version) > 0)) {
				return fmt.Errorf("%s: incompatible go or explicit toolchain", file)
			}
			for _, ex := range src.Exclude {
				if protected(ex.Mod.Path) {
					return fmt.Errorf("cannot exclude generator dependency %s", ex.Mod.Path)
				}
				if err := dst.AddExclude(ex.Mod.Path, ex.Mod.Version); err != nil {
					return err
				}
			}
			if err := collectModuleSums(filepath.Join(filepath.Dir(file), "go.sum"), sums); err != nil {
				return err
			}
			for _, r := range src.Require {
				if pin := pins[r.Mod.Path]; pin != "" {
					if local[r.Mod.Path] == "" && semver.Compare(r.Mod.Version, pin) > 0 {
						return fmt.Errorf("conflicting generator version for %s", r.Mod.Path)
					}
					continue
				}
				if prev := required[r.Mod.Path]; prev != "" && prev != r.Mod.Version {
					return fmt.Errorf("conflicting custom versions for %s: %s and %s", r.Mod.Path, prev, r.Mod.Version)
				}
				required[r.Mod.Path] = r.Mod.Version
				if err := dst.AddRequire(r.Mod.Path, r.Mod.Version); err != nil {
					return err
				}
			}
			for _, r := range src.Replace {
				next := r.New
				if next.Version == "" {
					if !filepath.IsAbs(next.Path) {
						next.Path = filepath.Join(filepath.Dir(file), next.Path)
					}
					next.Path, err = filepath.Abs(next.Path)
					if err != nil {
						return err
					}
				}
				// A generator built from released modules has no checkout of its own to defend, so the
				// checkout the consumer declares is used.
				if protected(r.Old.Path) && (local[r.Old.Path] != "" || r.Old.Version != "" || next.Version != "") {
					if next.Version != "" || local[r.Old.Path] == "" || filepath.Clean(local[r.Old.Path]) != next.Path {
						return fmt.Errorf("cannot replace generator dependency %s", r.Old.Path)
					}
					continue
				}
				if prev, ok := replaced[r.Old]; ok && prev != next {
					return fmt.Errorf("conflicting custom replacements for %s", r.Old)
				}
				if resolved := project.HostModules[r.Old.Path]; resolved != "" && r.Old.Version == "" && next.Path != resolved {
					return fmt.Errorf("custom replacement disagrees with imported package module %s", r.Old.Path)
				}
				replaced[r.Old] = next
				if err := dst.AddReplace(r.Old.Path, r.Old.Version, next.Path, next.Version); err != nil {
					return err
				}
			}
		}
	}
	if len(sums) > 0 {
		var out strings.Builder
		for _, key := range slices.Sorted(maps.Keys(sums)) {
			fmt.Fprintln(&out, key, sums[key])
		}
		if err := os.WriteFile(filepath.Join(backend, "go.sum"), []byte(out.String()), 0644); err != nil {
			return err
		}
	}
	if err := keepDefaultModules(dst, backend, defaults); err != nil {
		return err
	}
	for _, r := range dst.Replace {
		if r.New.Version != "" || !filepath.IsAbs(r.New.Path) {
			continue
		}
		rel, err := filepath.Rel(baseDir, r.New.Path)
		if err != nil {
			return fmt.Errorf("cannot relativize replacement for %s", r.Old.Path)
		}
		r.New.Path = "./" + filepath.ToSlash(rel)
		if err := dst.AddReplace(r.Old.Path, r.Old.Version, r.New.Path, ""); err != nil {
			return err
		}
	}
	dst.Cleanup()
	data, err = dst.Format()
	if err != nil {
		return err
	}
	return os.WriteFile(target, data, 0644)
}
