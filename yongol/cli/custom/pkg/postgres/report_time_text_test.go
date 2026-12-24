//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what reportTimeText — 써 넣는 값의 시각→글자 캐스트(::TEXT, CAST AS VARCHAR, 시각 타입 경유, WITH·ON CONFLICT 포함)만 캐스트 위치에 MOV-005로 진단하고 WHERE·SELECT 결과·RETURNING·시각 아닌 값은 넘긴다
package postgres

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestReportTimeText(t *testing.T) {
	cases := []struct {
		sql  string
		want int
	}{
		{"UPDATE users SET totp_verified_at = NOW()::TEXT WHERE id = @id;", 1},
		{"UPDATE users SET a = CAST(CURRENT_TIMESTAMP AS VARCHAR), b = LOCALTIMESTAMP::text WHERE id = @id;", 2},
		{"UPDATE users SET a = NOW()::TIMESTAMP::TEXT WHERE id = @id;", 1},
		{"UPDATE users SET a = COALESCE(CURRENT_DATE::CHAR(10), '') WHERE id = @id;", 1},
		{"INSERT INTO logs (at) VALUES (clock_timestamp()::text);", 1},
		{"INSERT INTO logs (at) SELECT now()::text;", 1},
		{"INSERT INTO logs (id, at) VALUES (@id, NOW()) ON CONFLICT (id) DO UPDATE SET at = NOW()::TEXT;", 1},
		{"WITH u AS (UPDATE users SET a = NOW()::text WHERE id = @id RETURNING id) SELECT id FROM u;", 1},
		{"UPDATE users SET totp_verified_at = NOW() WHERE id = @id;", 0},
		{"UPDATE users SET totp_verified_at = NULL WHERE id = @id;", 0},
		{"UPDATE users SET a = @a::text WHERE id = @id;", 0},
		{"UPDATE users SET a = CURRENT_USER::text WHERE id = @id;", 0},
		{"UPDATE users SET a = @a WHERE day::text = NOW()::text;", 0},
		{"SELECT NOW()::TEXT AS at FROM users LIMIT 1;", 0},
		{"INSERT INTO logs (at) VALUES (NOW()) RETURNING at::text;", 0},
	}
	for _, c := range cases {
		src := "-- name: Q :exec\n" + c.sql
		qf, stmts := testQueryFile(t, src)
		if _, ok := convertQuery(qf, stmts[0], ""); !ok {
			t.Fatalf("%s: not converted: %v", c.sql, qf.diags)
		}
		var got []int
		for _, d := range qf.diags {
			if d.Code == schema.CodeQueryTimeText {
				got = append(got, d.Pos.Col)
			}
		}
		if len(got) != c.want {
			t.Errorf("%s: %d MOV-005 (all %v), want %d", c.sql, len(got), qf.diags, c.want)
		}
		if at := strings.Index(c.sql, "::TEXT") + 1; c.want == 1 && len(got) == 1 && at > 0 && got[0] != at {
			t.Errorf("%s: col %d, want %d (the cast)", c.sql, got[0], at)
		}
	}
}
