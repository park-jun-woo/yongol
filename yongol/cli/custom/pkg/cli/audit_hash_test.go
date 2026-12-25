//ff:func feature=cli type=test control=iteration dimension=1
//ff:what auditHash — 목록을 만든 뒤 파일이 커지거나 다른 파일로 바뀌면 오류
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAuditHash(t *testing.T) {
	dir := writeTree(t, map[string]string{"grown": "a", "swapped": "a", "other": "a"})
	r, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	tree, err := auditTree(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := auditHash(r, "grown", tree["grown"], nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "grown"), []byte("ab"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, "other"), filepath.Join(dir, "swapped")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"grown", "swapped"} {
		if sum, err := auditHash(r, name, tree[name], nil); err == nil || sum != "" {
			t.Errorf("%s: %q %v", name, sum, err)
		}
	}
}
