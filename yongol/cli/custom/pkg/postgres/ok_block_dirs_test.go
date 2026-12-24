//ff:func feature=postgres type=test-helper control=iteration dimension=1
//ff:what okBlockDirs — 시험용: 바른 예 블록을 임시 폴더에 쓰고 파싱할 폴더 목록을 돌려준다(경로 없는 블록은 폴더 하나씩, 경로 있는 블록은 한 specs 아래 함께)
package postgres

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// okBlockDirs writes the blocks under temporary directories and returns
// the directories to parse: a block without a path gets a directory of
// its own (as example.sql); blocks with a path are written under one
// shared specs root and their parent directories are returned once each.
func okBlockDirs(t *testing.T, blocks []okBlock) []string {
	t.Helper()
	specs := t.TempDir()
	var dirs []string
	for _, b := range blocks {
		dir, name := t.TempDir(), "example.sql"
		if b.path != "" {
			dir, name = filepath.Split(filepath.Join(specs, b.path))
		}
		if err := os.MkdirAll(dir, 0o755); err != nil || os.WriteFile(filepath.Join(dir, name), []byte(b.body), 0o644) != nil {
			t.Fatalf("write %s%s: %v", dir, name, err)
		}
		if !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}
