//ff:func feature=postgres type=test control=sequence
//ff:what parseSource — Scan·Parse 오류는 파일 전체를 문법 진단 하나로, 정상 파일은 조각과 주석 표시·문장 진단으로 바꾼다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseSource(t *testing.T) {
	// Scan error (unterminated string): Scan itself fails.
	frags, diags := parseSource(source{path: "s.sql", src: []byte("CREATE TABLE t (id int);\nSELECT 'abc")})
	want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "s.sql", Line: 2, Col: 8}, Code: schema.CodeSyntax, Message: `unterminated quoted string at or near "'abc"`, Basis: []string{"pg_query raised it in scanner_yyerror (scan.l:1258)"}}
	if frags != nil || len(diags) != 1 || !diagnostic.Equal(diags[0], filledDiag(want)) {
		t.Errorf("scan error: frags=%v diags=%v", frags, diags)
	}

	// Parse error: tokens scan fine, the grammar rejects them.
	frags, diags = parseSource(source{path: "p.sql", src: []byte("CREATE TABLE t (id int);\nCREATE TABLE (")})
	want = diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "p.sql", Line: 2, Col: 14}, Code: schema.CodeSyntax, Message: `syntax error at or near "("`, Basis: []string{"pg_query raised it in scanner_yyerror (scan.l:1258)"}}
	if frags != nil || len(diags) != 1 || !diagnostic.Equal(diags[0], filledDiag(want)) {
		t.Errorf("parse error: frags=%v diags=%v", frags, diags)
	}

	// Valid file: one fragment per statement, annotations attached, statement diagnostics kept.
	sql := "-- @archived\nCREATE TABLE t (\n  id int -- @sensitive\n);\nDROP TABLE x;\n"
	frags, diags = parseSource(source{path: "ok.sql", src: []byte(sql)})
	if len(frags) != 2 || !frags[0].create || frags[1].delta != nil {
		t.Fatalf("frags = %+v", frags)
	}
	tb := frags[0].delta
	if tb.Name != "t" || !tb.Archived || len(tb.Columns) != 1 || !tb.Columns[0].Sensitive {
		t.Errorf("table = %+v", *tb)
	}
	if tb.Pos != (diagnostic.Pos{File: "ok.sql", Line: 2, Col: 1}) {
		t.Errorf("table pos = %+v", tb.Pos)
	}
	if len(diags) != 1 || diags[0].Code != schema.CodeUnsupportedStatement || diags[0].Pos != (diagnostic.Pos{File: "ok.sql", Line: 5, Col: 1}) {
		t.Errorf("diags = %v", diags)
	}

	// Empty file: nothing to convert, nothing reported.
	frags, diags = parseSource(source{path: "e.sql"})
	if len(frags) != 0 || diags != nil {
		t.Errorf("empty: frags=%v diags=%v", frags, diags)
	}
}
