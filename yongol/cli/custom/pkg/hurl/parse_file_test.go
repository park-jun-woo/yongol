//ff:func feature=hurl type=test control=sequence
//ff:what ParseFile — 읽은 파일을 파싱(경로가 진단 위치에), 읽지 못하면 항목 없는 파일과 HUP-001 하나
package hurl

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseFile(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.hurl")
	bad := filepath.Join(dir, "bad.hurl")
	if err := os.WriteFile(good, []byte("GET http://a\nHTTP 200\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte("GET http://a\nHTTP 2000x\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	f, diags := ParseFile(good)
	if f.Path != good || len(f.Entries) != 1 || f.Entries[0].Request.Method != "GET" || f.Entries[0].Request.Pos != (diagnostic.Pos{File: good, Line: 1, Col: 1}) || f.Entries[0].Response.Status != 200 || diags != nil {
		t.Errorf("ParseFile(good) = %+v, %v", f, diags)
	}

	f, diags = ParseFile(bad)
	want := []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: bad, Line: 2, Col: 10}, Phase: diagnostic.PhaseParse, Code: CodeSyntax, Level: diagnostic.LevelCheck, Message: "Parsing literal: expecting 'line_terminator'"}}
	if f.Path != bad || f.Entries != nil || !slices.EqualFunc(diags, want, diagnostic.Equal) {
		t.Errorf("ParseFile(bad) = %+v, %v; want %v", f, diags, want)
	}

	missing := filepath.Join(dir, "missing.hurl")
	f, diags = ParseFile(missing)
	want = []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: missing}, Phase: diagnostic.PhaseParse, Code: CodeRead, Level: diagnostic.LevelCheck, Message: "open " + missing + ": no such file or directory"}}
	if f == nil || f.Path != missing || f.Entries != nil || !slices.EqualFunc(diags, want, diagnostic.Equal) {
		t.Errorf("ParseFile(missing) = %+v, %v; want %v", f, diags, want)
	}
}
