//ff:func feature=postgres type=test control=sequence
//ff:what 읽기·문법 진단 코드 — 같은 깨진 입력이 DDL 경로에서는 PGP-001·PGP-002, 쿼리 경로에서는 MOP-001·MOP-002로 나온다
package postgres

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestReadSyntaxCodes(t *testing.T) {
	bad := []byte("SELECT FROM WHERE;\n")
	if _, d := ParseFile("bad.sql", bad); len(d) != 1 || d[0].Code != schema.CodeSyntax {
		t.Errorf("DDL syntax: %v", d)
	}
	if _, d := ParseQueryFile("bad.sql", bad); len(d) != 1 || d[0].Code != schema.CodeQuerySyntax {
		t.Errorf("query syntax: %v", d)
	}
	if _, d := ParseQueryFile("scan.sql", []byte("SELECT 'x;\n")); len(d) != 1 || d[0].Code != schema.CodeQuerySyntax {
		t.Errorf("query scan: %v", d)
	}

	// A dangling symlink is an unreadable file; a missing directory is unreadable too.
	dir := t.TempDir()
	if err := os.Symlink(filepath.Join(dir, "gone.sql"), filepath.Join(dir, "x.sql")); err != nil {
		t.Fatal(err)
	}
	if _, d := ParseDir(dir); len(d) != 1 || d[0].Code != schema.CodeRead {
		t.Errorf("DDL read: %v", d)
	}
	// For the query path the unreadable file sits in a feature folder.
	feat := filepath.Join(dir, "post")
	if err := os.Mkdir(feat, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(feat, "gone.sql"), filepath.Join(feat, "x.sql")); err != nil {
		t.Fatal(err)
	}
	if _, d := ParseQueryDir(dir); len(d) != 2 || d[0].Code != schema.CodeQueryRead || d[1].Code != schema.CodeQueryRootFile {
		t.Errorf("query read: %v", d)
	}
	missing := filepath.Join(dir, "none")
	if _, d := ParseDir(missing); len(d) != 1 || d[0].Code != schema.CodeRead {
		t.Errorf("DDL missing dir: %v", d)
	}
	if _, d := ParseQueryDir(missing); len(d) != 1 || d[0].Code != schema.CodeQueryRead {
		t.Errorf("query missing dir: %v", d)
	}
}
