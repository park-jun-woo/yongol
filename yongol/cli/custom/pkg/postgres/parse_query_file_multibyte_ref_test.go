//ff:func feature=postgres type=test control=sequence
//ff:what ParseQueryFile — 한글이 든 sqlc 호출을 덮어쓴 뒤 난 문법 오류도 원본의 바른 바이트 열을 가리킨다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseQueryFile_MultibyteRef(t *testing.T) {
	// sqlc.arg('가나다') is 19 bytes but 13 characters; it is overwritten by
	// "$1" and spaces (17 characters) before Parse. The second "," is byte
	// col 31 of line 2; counting the cursor in characters of the original
	// text would land past the end of the line.
	src := "-- name: A :one\nSELECT sqlc.arg('가나다'), , 1;\n"
	_, diags := ParseQueryFile("q.sql", []byte(src))
	want := []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: "q.sql", Line: 2, Col: 31}, Code: schema.CodeQuerySyntax,
		Message: `syntax error at or near ","`, Basis: []string{"pg_query raised it in scanner_yyerror (scan.l:1258)"}}}
	if !equalDiags(diags, filledDiags(want)) {
		t.Errorf("diags = %+v, want %+v", diags, filledDiags(want))
	}
}
