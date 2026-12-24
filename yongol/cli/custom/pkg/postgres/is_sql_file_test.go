//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what isSQLFile — 숨김 아닌 *.sql 일반 파일만 입력으로 받고 디렉터리·숨김·다른 확장자는 거른다
package postgres

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsSQLFile(t *testing.T) {
	dir := t.TempDir()
	want := map[string]bool{
		"users.sql":          true,
		"notes.txt":          false,
		".latest_schema.sql": false,
		"UPPER.SQL":          false,
		"sql":                false,
		"users.sql.bak":      false,
		"dir.sql":            false, // a directory
		"0001_init.up.sql":   true,
		"한글.sql":             true,
	}
	if err := os.Mkdir(filepath.Join(dir, "dir.sql"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name := range want {
		err := os.WriteFile(filepath.Join(dir, name), []byte("SELECT 1;"), 0o644)
		if err != nil && name != "dir.sql" {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != len(want) {
		t.Fatalf("ReadDir: %d entries, err=%v", len(entries), err)
	}
	for _, e := range entries {
		if got := isSQLFile(e); got != want[e.Name()] {
			t.Errorf("isSQLFile(%q) = %v, want %v", e.Name(), got, want[e.Name()])
		}
	}
}
