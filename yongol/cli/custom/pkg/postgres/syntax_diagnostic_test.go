//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what syntaxDiagnostic — pg_query 문자 단위 커서를 읽힌 본문 기준 바이트 열로 바꿔(한글 주석 뒤·덮어쓴 본문 포함) 원문 메시지·근거(Context·발생 위치)를 담은 진단을 만든다
package postgres

import (
	"errors"
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
	"github.com/pganalyze/pg_query_go/v6/parser"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSyntaxDiagnostic(t *testing.T) {
	const scanl = "pg_query raised it in scanner_yyerror (scan.l:1258)"
	cases := []struct {
		name   string
		sql    string
		parsed string // text given to pg_query; "" means sql
		err    error  // nil: use pg.Parse(parsed)'s error
		want   diagnostic.Pos
		msg    string
		basis  []string
	}{
		// Cursorpos 33 (characters); the 한글 line is 17 bytes but 8 characters,
		// so the ")" is line 2 col 24 (a byte cursor would give col 16).
		{name: "korean comment line before", sql: "-- 한글 주석\nCREATE TABLE t (id int,);",
			want: diagnostic.Pos{File: "t.sql", Line: 2, Col: 24}, msg: `syntax error at or near ")"`, basis: []string{scanl}},
		// "(" is character 22 but byte 26 on the same line.
		{name: "korean comment same line", sql: "/* 한글 */ CREATE TABLE (",
			want: diagnostic.Pos{File: "t.sql", Line: 1, Col: 27}, msg: `syntax error at or near "("`, basis: []string{scanl}},
		{name: "scan error", sql: "SELECT 'abc",
			want: diagnostic.Pos{File: "t.sql", Line: 1, Col: 8}, msg: `unterminated quoted string at or near "'abc"`, basis: []string{scanl}},
		// The query text had f('가') (8 bytes, 6 characters) overwritten by
		// "$1" and 6 spaces: the cursor counts characters of the overwritten
		// text, so the second "," is byte col 18 of the original (counting
		// characters of the original would give col 20).
		{name: "overwritten text has fewer characters", sql: "SELECT f('가'), ,;", parsed: "SELECT $1      , ,;",
			want: diagnostic.Pos{File: "t.sql", Line: 1, Col: 18}, msg: `syntax error at or near ","`, basis: []string{scanl}},
		{name: "not a parser error", sql: "SELECT 1;", err: errors.New("boom"),
			want: diagnostic.Pos{File: "t.sql", Line: 1, Col: 1}, msg: "boom"},
		{name: "unknown cursor", sql: "SELECT 1;", err: &parser.Error{Message: "bad", Cursorpos: 0, Funcname: "fn", Filename: "x.c", Lineno: 7},
			want: diagnostic.Pos{File: "t.sql", Line: 1, Col: 1}, msg: "bad", basis: []string{"pg_query raised it in fn (x.c:7)"}},
		{name: "cursor past end", sql: "ab\ncd", err: &parser.Error{Message: "eof", Cursorpos: 10, Context: "near cd"},
			want: diagnostic.Pos{File: "t.sql", Line: 2, Col: 3}, msg: "eof", basis: []string{"pg_query context: near cd", "pg_query raised it in  (:0)"}},
	}
	for _, c := range cases {
		parsed := c.parsed
		if parsed == "" {
			parsed = c.sql
		}
		err := c.err
		if err == nil {
			_, err = pg.Parse(parsed)
		}
		d := syntaxDiagnostic(newSourceFile("t.sql", c.sql), parsed, schema.CodeSyntax, err)
		if d.Pos != c.want || d.Code != schema.CodeSyntax || d.Message != c.msg || !slices.Equal(d.Basis, c.basis) ||
			d.Level != diagnostic.LevelCheck || d.Phase != diagnostic.PhaseParse {
			t.Errorf("%s: got %+v, want %v %s %q %q", c.name, d, c.want, schema.CodeSyntax, c.msg, c.basis)
		}
	}
}
