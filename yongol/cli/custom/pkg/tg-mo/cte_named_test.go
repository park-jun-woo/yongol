//ff:func feature=tgmo type=test control=sequence
//ff:what cteNamed — WITH 멤버 이름이면 참(대소문자 무시), DDL 테이블 이름·WITH 없는 쿼리는 거짓
package tgmo

import "testing"

func TestCteNamed(t *testing.T) {
	qs := parseQueries(t, "dbs/main/models/x/q.sql", `-- name: Recent :many
WITH recent AS (SELECT id FROM users) SELECT id FROM recent;

-- name: Plain :many
SELECT id FROM users;
`)
	if len(qs) != 2 {
		t.Fatalf("queries: %d", len(qs))
	}
	if !cteNamed(&qs[0], "recent") || !cteNamed(&qs[0], "RECENT") {
		t.Error("recent: want WITH member")
	}
	if cteNamed(&qs[0], "users") {
		t.Error("users: not a WITH member")
	}
	if cteNamed(&qs[1], "recent") {
		t.Error("plain: no WITH")
	}
}
