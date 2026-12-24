//ff:func feature=generate type=test control=sequence
//ff:what dedupeImports 시험 — 같은 이름·경로는 하나로, 이름 다르면 둘 다, 겹침 없으면 그대로, 파싱·쓰기 실패
package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDedupeImports(t *testing.T) {
	dup := "package db\n\nimport (\n\t\"github.com/jackc/pgx/v5/pgtype\"\n\tpgtype \"github.com/jackc/pgx/v5/pgtype\"\n\tpg \"github.com/jackc/pgx/v5/pgtype\"\n)\n\nfunc f() {}\n\nvar _ pgtype.Text\nvar _ pg.Text\n"
	clean := "package db\n\nimport \"fmt\"\n\nvar _ = fmt.Sprint\n"
	dir := writeTree(t, map[string]string{"dup.go": dup, "clean.go": clean, "bad.go": "package", "ro.go": dup})
	if err := dedupeImports(filepath.Join(dir, "dup.go")); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "dup.go"))
	if strings.Count(string(got), "pgx/v5/pgtype") != 2 || !strings.Contains(string(got), "pg \"github.com") {
		t.Errorf("dup.go:\n%s", got)
	}
	if err := dedupeImports(filepath.Join(dir, "clean.go")); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "clean.go")); string(got) != clean {
		t.Errorf("clean.go changed:\n%s", got)
	}
	if err := dedupeImports(filepath.Join(dir, "bad.go")); err == nil {
		t.Error("bad source: want an error")
	}
	os.Chmod(filepath.Join(dir, "ro.go"), 0o444)
	if err := dedupeImports(filepath.Join(dir, "ro.go")); err == nil {
		t.Error("read-only file: want a write error")
	}
}
