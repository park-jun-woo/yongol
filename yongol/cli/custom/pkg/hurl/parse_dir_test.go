//ff:func feature=hurl type=test control=sequence
//ff:what ParseDir — 하위 폴더 포함 .hurl을 이름 순으로 모두 파싱(빈 파일·실패한 파일도 남김), 진단은 폴더 진단 뒤 파일 순
package hurl

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseDir(t *testing.T) {
	dir := t.TempDir()
	a, b, c := filepath.Join(dir, "a.hurl"), filepath.Join(dir, "b.hurl"), filepath.Join(dir, "sub", "c.hurl")
	err := errors.Join(
		os.MkdirAll(filepath.Join(dir, "sub"), 0o755),
		os.WriteFile(a, []byte("GET http://a\nHTTP 2000x\n"), 0o644),
		os.WriteFile(b, []byte("POST http://b\n\nPUT http://c\n"), 0o644),
		os.WriteFile(c, []byte("# only a comment\n"), 0o644),
		os.WriteFile(filepath.Join(dir, "skip.txt"), []byte("not hurl"), 0o644),
	)
	if err != nil {
		t.Fatal(err)
	}

	files, diags := ParseDir(dir)
	if len(files) != 3 || files[0].Path != a || files[1].Path != b || files[2].Path != c {
		t.Fatalf("ParseDir files = %+v; want a.hurl, b.hurl, sub/c.hurl", files)
	}
	if files[0].Entries != nil || len(files[1].Entries) != 2 || files[1].Entries[0].Request.Method != "POST" || files[1].Entries[1].Request.Method != "PUT" || files[1].Entries[1].Request.Pos != (diagnostic.Pos{File: b, Line: 3, Col: 1}) || files[2].Entries != nil {
		t.Errorf("ParseDir entries = %+v", files)
	}
	want := []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: a, Line: 2, Col: 10}, Phase: diagnostic.PhaseParse, Code: CodeSyntax, Level: diagnostic.LevelCheck, Message: "Parsing literal: expecting 'line_terminator'"}}
	if !slices.EqualFunc(diags, want, diagnostic.Equal) {
		t.Errorf("ParseDir diags = %v, want %v", diags, want)
	}

	missing := filepath.Join(dir, "missing")
	files, diags = ParseDir(missing)
	want = []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: missing}, Phase: diagnostic.PhaseParse, Code: CodeRead, Level: diagnostic.LevelCheck, Message: "lstat " + missing + ": no such file or directory"}}
	if files == nil || len(files) != 0 || !slices.EqualFunc(diags, want, diagnostic.Equal) {
		t.Errorf("ParseDir(missing) = %+v, %v; want an empty list, %v", files, diags, want)
	}
}
