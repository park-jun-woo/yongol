//ff:func feature=postgres type=test control=sequence
//ff:what parseQuerySource — Scan 오류·Parse 오류는 파일 전체를 문법 진단 하나로(앞선 sqlc 호출 진단은 남김), 성공하면 쿼리(출처 feature 포함)·고아 name·embed 진단을 낸다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestParseQuerySource(t *testing.T) {
	// Scan error: unterminated string.
	q, d := parseQuerySource(source{path: "a.sql", src: []byte("-- name: A :one\nSELECT 'x;\n")})
	if len(q) != 0 || len(d) != 1 || d[0].Code != schema.CodeQuerySyntax {
		t.Errorf("scan error: %v %v", q, d)
	}

	// Parse error after a malformed sqlc call: both are reported.
	q, d = parseQuerySource(source{path: "b.sql", src: []byte("-- name: B :one\nSELECT sqlc.nope(x) FROM;\n")})
	if got := diagLines(d); len(q) != 0 || len(got) != 2 || d[0].Code != schema.CodeQueryParam || d[1].Code != schema.CodeQuerySyntax {
		t.Errorf("parse error: %v %q", q, got)
	}

	// Success: the embed is rewritten to users.* and taken by the result
	// column; a name comment after the last statement is an orphan.
	src := "-- name: C :one\nSELECT sqlc.embed(users), o.id FROM users JOIN orders o ON o.user_id = users.id WHERE users.id = @id;\n-- name: D :one\n"
	q, d = parseQuerySource(source{path: "c.sql", src: []byte(src), feature: "post"})
	if len(q) != 1 || q[0].Feature != "post" || len(q[0].Stmt.Columns) != 2 || !q[0].Stmt.Columns[0].Embed || q[0].Stmt.Columns[0].Expr != "sqlc.embed(users)" || q[0].Stmt.Columns[0].Table != "users" {
		t.Fatalf("queries = %+v", q)
	}
	if got := diagLines(d); len(got) != 1 || got[0] != "3:1 MOP-004 name comment \"-- name: D :one\" is followed by no statement" {
		t.Errorf("diags = %q", got)
	}
}
