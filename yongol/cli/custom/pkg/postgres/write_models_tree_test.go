//ff:func feature=postgres type=test-helper control=iteration dimension=1
//ff:what writeModelsTree — 시험용: 임시 폴더에 파일(이름이 /로 끝나면 폴더, 내용이 "->"로 시작하면 끊긴 심볼릭 링크)을 쓰고 그 폴더를 돌려준다
package postgres

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeModelsTree writes files under a new temporary directory and
// returns it. A name ending in "/" is a directory; a body starting with
// "->" makes a symbolic link to that (missing) target instead of a file.
func writeModelsTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, name)
		err := os.MkdirAll(filepath.Dir(p), 0o755)
		switch {
		case err != nil:
		case strings.HasSuffix(name, "/"):
			err = os.MkdirAll(p, 0o755)
		case strings.HasPrefix(body, "->"):
			err = os.Symlink(filepath.Join(dir, body[2:]), p)
		default:
			err = os.WriteFile(p, []byte(body), 0o644)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
