//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what readSQLDir — *.sql만 이름 순으로 읽고, 읽지 못한 디렉터리·파일은 주어진 코드(PGP-001·MOP-001)로 진단한다
package postgres

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestReadSQLDir(t *testing.T) {
	// Missing directory: one read diagnostic, with the given code, at the
	// directory, no sources.
	missing := filepath.Join(t.TempDir(), "nope")
	// The message is the OS error verbatim.
	srcs, diags := readSQLDir(missing, schema.CodeQueryRead)
	_, osErr := os.ReadDir(missing)
	want := filledDiag(diagnostic.Diagnostic{Pos: diagnostic.Pos{File: missing}, Code: schema.CodeQueryRead, Message: osErr.Error()})
	if srcs != nil || len(diags) != 1 || !diagnostic.Equal(diags[0], want) {
		t.Fatalf("missing dir: srcs=%v diags=%v", srcs, diags)
	}

	dir := t.TempDir()
	files := map[string]string{
		"b.sql":       "CREATE TABLE b (id int);",
		"a.sql":       "CREATE TABLE a (id int);",
		"c.txt":       "not ddl",
		".hidden.sql": "CREATE TABLE h (id int);",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "sub.sql"), 0o755); err != nil {
		t.Fatal(err)
	}
	// x.sql is a dangling symlink: listed as a non-directory entry, but unreadable.
	if err := os.Symlink(filepath.Join(dir, "gone.sql"), filepath.Join(dir, "x.sql")); err != nil {
		t.Fatal(err)
	}

	srcs, diags = readSQLDir(dir, schema.CodeRead)
	if len(srcs) != 2 || srcs[0].path != filepath.Join(dir, "a.sql") || srcs[1].path != filepath.Join(dir, "b.sql") {
		t.Fatalf("srcs = %+v", srcs)
	}
	if string(srcs[0].src) != files["a.sql"] || string(srcs[1].src) != files["b.sql"] {
		t.Errorf("contents = %q, %q", srcs[0].src, srcs[1].src)
	}
	xs := filepath.Join(dir, "x.sql")
	_, osErr = os.ReadFile(xs)
	want = filledDiag(diagnostic.Diagnostic{Pos: diagnostic.Pos{File: xs}, Code: schema.CodeRead, Message: osErr.Error()})
	if len(diags) != 1 || !diagnostic.Equal(diags[0], want) {
		t.Errorf("diags = %v", diags)
	}

	// Empty directory: nothing read, nothing reported.
	srcs, diags = readSQLDir(t.TempDir(), schema.CodeRead)
	if srcs != nil || diags != nil {
		t.Errorf("empty dir: srcs=%v diags=%v", srcs, diags)
	}
}
