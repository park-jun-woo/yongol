//ff:func feature=cli type=test-helper control=sequence
//ff:what replaceIn — 파일 안의 글 한 곳을 바꾼다(그 글이 없으면 시험의 잘못)
package cli

import (
	"os"
	"strings"
	"testing"
)

// replaceIn replaces the first from in the file with to.
func replaceIn(t *testing.T, file, from, to string) {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil || !strings.Contains(string(b), from) {
		t.Fatalf("%s has no %q (%v)", file, from, err)
	}
	if err := os.WriteFile(file, []byte(strings.Replace(string(b), from, to, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
}
