//ff:func feature=csst type=test-helper control=iteration dimension=1
//ff:what exampleDir — 프런트 예시(첫 "<!-- path -->" 줄까지는 page.html)를 임시 프런트 폴더에 쓴다
package csst

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// exampleFileRe is the line that starts a file in a frontend example.
var exampleFileRe = regexp.MustCompile(`^<!-- ([a-z][\w./-]*\.(?:html|yaml|tsx)) -->$`)

// exampleDir writes a frontend example as a temporary frontend directory,
// the way the examples of the stml module are written: lines up to the
// first "<!-- path -->" line belong to page.html.
func exampleDir(t *testing.T, example string) string {
	t.Helper()
	files := map[string]string{}
	cur := "page.html"
	for _, line := range strings.Split(strings.TrimRight(example, "\n"), "\n") {
		if m := exampleFileRe.FindStringSubmatch(line); m != nil {
			cur = m[1]
			continue
		}
		files[cur] += line + "\n"
	}
	dir := t.TempDir()
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
