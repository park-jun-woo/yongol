//ff:func feature=generate type=util control=iteration dimension=1
//ff:what writeFiles — 상대 경로 → 내용 표를 폴더 아래에 쓴다(경로 순, 하위 폴더는 만든다)
package generate

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
)

// writeFiles writes every file of files (relative slash path → content)
// under dir, in path order, creating the folders on the way.
func writeFiles(dir string, files map[string][]byte) error {
	for _, rel := range slices.Sorted(maps.Keys(files)) {
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, files[rel], 0o644); err != nil {
			return err
		}
	}
	return nil
}
