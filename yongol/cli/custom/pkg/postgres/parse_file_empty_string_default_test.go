//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what ParseFile 회귀 — DEFAULT ''·숫자·식 기본값을 모두 "있음"으로, 원문 그대로 읽는다(레거시는 ''를 없음으로 봄)
package postgres

import "testing"

func TestParseFile_EmptyStringDefault(t *testing.T) {
	sql := "CREATE TABLE users (\n" +
		"  email TEXT NOT NULL DEFAULT '',\n" +
		"  n BIGINT NOT NULL DEFAULT 0,\n" +
		"  ok BOOLEAN NOT NULL DEFAULT FALSE,\n" +
		"  at TIMESTAMPTZ NOT NULL DEFAULT now(),\n" +
		"  memo TEXT -- @nullable\n" +
		");\n"
	tables, diags := ParseFile("users.sql", []byte(sql))
	if len(diags) != 0 || len(tables) != 1 {
		t.Fatalf("tables=%d diags=%v", len(tables), diags)
	}
	want := map[string]string{"email": "''", "n": "0", "ok": "FALSE", "at": "now()"}
	for name, def := range want {
		c := tables[0].Column(name)
		if c == nil || !c.HasDefault || c.Default != def {
			t.Errorf("%s: got %+v, want HasDefault with %q", name, c, def)
		}
	}
	if memo := tables[0].Column("memo"); memo.HasDefault || memo.Default != "" {
		t.Errorf("memo: got default %q, want none", memo.Default)
	}
}
