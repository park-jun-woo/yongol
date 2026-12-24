//ff:func feature=hurl type=test control=sequence
//ff:what Parse — 요청·응답 값과 위치, BOM 건너뜀, UTF-8 아님은 HUP-001, 문법 오류는 항목 없이 HUP-002 하나(정규식은 Go 오류 원문을 Basis에), 무시된 입력은 정렬해 함께
package hurl

import (
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParse(t *testing.T) {
	diag := func(line, col int, code, msg string) diagnostic.Diagnostic {
		return diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "t.hurl", Line: line, Col: col}, Phase: diagnostic.PhaseParse, Code: code, Level: diagnostic.LevelCheck, Message: msg}
	}

	f, diags := Parse("t.hurl", []byte("GET http://a\nHTTP/1.1 201\n"))
	if f.Path != "t.hurl" || len(f.Entries) != 1 || diags != nil {
		t.Fatalf("Parse(ok) = %+v, %v; want one entry, no diagnostics", f, diags)
	}
	q, p := f.Entries[0].Request, f.Entries[0].Response
	if q.Method != "GET" || q.Pos != (diagnostic.Pos{File: "t.hurl", Line: 1, Col: 1}) || len(q.URL.Parts) != 1 || q.URL.Parts[0].Text != "http://a" || q.URL.Pos != (diagnostic.Pos{File: "t.hurl", Line: 1, Col: 5}) {
		t.Errorf("Parse(ok) request = %+v", q)
	}
	if p == nil || p.Version != "HTTP/1.1" || p.Status != 201 || p.StatusAny || p.Pos != (diagnostic.Pos{File: "t.hurl", Line: 2, Col: 1}) {
		t.Errorf("Parse(ok) response = %+v", p)
	}

	f, diags = Parse("t.hurl", []byte("\uFEFFGET http://a\n"))
	if len(f.Entries) != 1 || f.Entries[0].Request.Pos != (diagnostic.Pos{File: "t.hurl", Line: 1, Col: 1}) || f.Entries[0].Response != nil || diags != nil {
		t.Errorf("Parse(BOM) = %+v, %v; want GET at 1:1 without response", f, diags)
	}

	f, diags = Parse("t.hurl", nil)
	if f == nil || f.Path != "t.hurl" || f.Entries != nil || diags != nil {
		t.Errorf("Parse(empty) = %+v, %v; want a file without entries", f, diags)
	}

	f, diags = Parse("t.hurl", []byte{'G', 0xff, '\n'})
	want := []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: "t.hurl"}, Phase: diagnostic.PhaseParse, Code: CodeRead, Level: diagnostic.LevelCheck, Message: "file is not valid UTF-8"}}
	if f.Path != "t.hurl" || f.Entries != nil || !slices.EqualFunc(diags, want, diagnostic.Equal) {
		t.Errorf("Parse(not UTF-8) = %+v, %v; want %v", f, diags, want)
	}

	f, diags = Parse("t.hurl", []byte("GET http://a\nHTTP 200\n[Asserts]\nbody matches /a(/\n"))
	want = []diagnostic.Diagnostic{diag(4, 15, CodeSyntax, "Parsing regex: invalid Regex expression: unclosed group")}
	want[0].Basis = []string{"error parsing regexp: missing closing ): `a(`"}
	if f.Entries != nil || !slices.EqualFunc(diags, want, diagnostic.Equal) {
		t.Errorf("Parse(bad regex) = %+v, %v; want %v", f, diags, want)
	}

	f, diags = Parse("t.hurl", []byte("get http://a\n"))
	want = []diagnostic.Diagnostic{diag(1, 1, CodeSyntax, "Parsing method: the HTTP method <get> is not valid. Did you mean GET?")}
	if f.Path != "t.hurl" || f.Entries != nil || !slices.EqualFunc(diags, want, diagnostic.Equal) {
		t.Errorf("Parse(bad method) = %+v, %v; want %v", f, diags, want)
	}

	twice := "GET http://a\nHTTP 200\n[Asserts]\nstatus == 200\n[Asserts]\nstatus == 201\n"
	ignored := diag(5, 1, CodeIgnoredInput, "Hurl 6.0.0 uses only the first [Asserts] section and ignores this [Asserts] section")
	f, diags = Parse("t.hurl", []byte(twice))
	if len(f.Entries) != 1 || f.Entries[0].Response == nil || len(f.Entries[0].Response.Sections) != 2 || !slices.EqualFunc(diags, []diagnostic.Diagnostic{ignored}, diagnostic.Equal) {
		t.Errorf("Parse(two [Asserts]) = %+v, %v; want one entry and %v", f, diags, ignored)
	}

	f, diags = Parse("t.hurl", []byte(twice+"\nGET http://b\nHTTP 2000x\n"))
	want = []diagnostic.Diagnostic{ignored, diag(9, 10, CodeSyntax, "Parsing literal: expecting 'line_terminator'")}
	if f.Entries != nil || !slices.EqualFunc(diags, want, diagnostic.Equal) {
		t.Errorf("Parse(ignored then syntax error) = %+v, %v; want no entries, %v", f, diags, want)
	}
}
