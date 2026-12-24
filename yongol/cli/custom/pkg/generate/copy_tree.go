//ff:func feature=generate type=util control=sequence
//ff:what copyTree — 공유 Go 소스와 명시한 리소스만 경로 그대로 복사한다(원본이 없으면 아무것도 안 한다, 대상의 옛 파일은 지우지 않는다)
package generate

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// copyTree copies Go sources, README.md and eligible embed resources under src to the same relative path
// under dst, overwriting and removing nothing. A missing src copies
// nothing.
func copyTree(src, dst string) error {
	embedded := map[string]bool{}
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if path == src && isNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if path != src && (strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "_") || d.Name() == "vendor" || d.Name() == "testdata") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || (filepath.Ext(path) != ".go" && d.Name() != "README.md") {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		dir := filepath.Dir(path)
		if !embedded[dir] && filepath.Ext(path) == ".go" {
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if bytes.Contains(b, []byte("//go:embed")) {
				embedded[dir] = true
				if err := copyEmbedded(dir, filepath.Join(dst, filepath.Dir(rel))); err != nil {
					return err
				}
			}
		}
		return copyFile(path, filepath.Join(dst, rel))
	})
	return err
}
