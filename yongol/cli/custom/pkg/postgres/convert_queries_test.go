//ff:func feature=postgres type=test control=sequence
//ff:what convertQueries — 문장마다 쿼리를 만들고 앞 쿼리 이름을 다음 문장 진단에 넘기며(쿼리가 안 된 문장 뒤에는 넘기지 않음), 끝 ; 없음을 진단한다
package postgres

import (
	"testing"
)

func TestConvertQueries(t *testing.T) {
	sql := "-- name: A :one\nSELECT 1;\nSELECT 2;\nSELECT 3;\n-- name: B :exec\nDELETE FROM t WHERE id = 1"
	qf, stmts := testQueryFile(t, sql)
	queries := convertQueries(qf, stmts)
	if len(queries) != 2 || queries[0].Name != "A" || queries[1].Name != "B" {
		t.Fatalf("queries = %+v", queries)
	}
	want := []string{
		"3:1 MOP-003 statement after query A has no \"-- name: <Name> :<kind>\" comment: a name covers one statement, and sqlc skips this one",
		"4:1 MOP-003 statement has no \"-- name: <Name> :<kind>\" comment: sqlc skips it",
		"6:27 MOP-008 the last statement is not terminated by \";\": sqlc rejects it (missing semicolon at end of file)",
	}
	if d := diagLines(qf.diags); len(d) != 3 || d[0] != want[0] || d[1] != want[1] || d[2] != want[2] {
		t.Errorf("diags = %q", d)
	}

	// No statements: nothing, and no semicolon check.
	qf, stmts = testQueryFile(t, "-- just a comment\n")
	if queries := convertQueries(qf, stmts); len(queries) != 0 || len(qf.diags) != 0 {
		t.Errorf("empty: %v %v", queries, qf.diags)
	}
}
