//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what queryOpaque — WITH·FROM 부분 쿼리·FROM 함수가 있거나 못 훑으면 참, 평범한 쿼리·WHERE 안 부분 쿼리는 거짓
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestQueryOpaque(t *testing.T) {
	qs := parseQueries(t, "dbs/main/models/x/q.sql", `-- name: Plain :many
SELECT u.id FROM users u JOIN posts p ON p.user_id = u.id WHERE u.email = @email;

-- name: Exists :many
SELECT id FROM users WHERE EXISTS (SELECT 1 FROM posts WHERE posts.user_id = users.id);

-- name: Cte :many
WITH recent AS (SELECT id FROM posts) SELECT id FROM recent;

-- name: Sub :many
SELECT id FROM (SELECT id FROM users) s;

-- name: Func :many
SELECT n FROM generate_series(1, 3) AS n;
`)
	want := []bool{false, false, true, true, true}
	if len(qs) != len(want) {
		t.Fatalf("queries: %d", len(qs))
	}
	for i := range qs {
		if got := queryOpaque(&qs[i]); got != want[i] {
			t.Errorf("%s: queryOpaque = %v, want %v", qs[i].Name, got, want[i])
		}
	}
	if !queryOpaque(&schema.Query{SQL: "SELEC nothing"}) {
		t.Error("unparsable: want opaque")
	}
}
