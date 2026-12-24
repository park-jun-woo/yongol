//ff:func feature=generate type=util control=iteration dimension=2
//ff:what copyAppHosts — 앱 custom/pkg 아래 Go 소스와 명시한 리소스를 생성 모듈에 복사하고 같은 패키지 경로를 중복 생성하지 않는다
package generate

import (
	"bytes"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func copyAppHosts(project *yongol.Fullstack, backend string) error {
	roots := []string{project.SpecsDir}
	if base := project.Manifest.Manifest.Extends; base != "" {
		roots = append(roots, filepath.Join(project.SpecsDir, base))
	}
	embedded := map[string]bool{}
	owners := map[string]string{}
	for _, root := range roots {
		for _, app := range slices.Sorted(maps.Keys(project.Apps)) {
			src := filepath.Join(root, app, "custom", "pkg")
			err := filepath.WalkDir(src, func(file string, d fs.DirEntry, err error) error {
				if file == src && os.IsNotExist(err) {
					return nil
				}
				if err != nil {
					return err
				}
				if strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "_") || d.Name() == "testdata" {
					if d.IsDir() {
						return filepath.SkipDir
					}
					return nil
				}
				if !d.Type().IsRegular() || filepath.Ext(file) != ".go" {
					return nil
				}
				rel, err := filepath.Rel(src, file)
				if err != nil {
					return err
				}
				dir := filepath.Dir(rel)
				if prev, ok := owners[dir]; ok && prev != src {
					return fmt.Errorf("multiple apps define backend package pkg/%s", dir)
				}
				owners[dir] = src
				if !embedded[dir] {
					b, err := os.ReadFile(file)
					if err != nil {
						return err
					}
					if bytes.Contains(b, []byte("//go:embed")) {
						embedded[dir] = true
						if err := copyEmbedded(filepath.Dir(file), filepath.Join(backend, "pkg", dir)); err != nil {
							return err
						}
					}
				}
				return copyFile(file, filepath.Join(backend, "pkg", rel))
			})
			if err != nil {
				return err
			}
		}
	}
	return nil
}
