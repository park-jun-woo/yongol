//ff:func feature=postgres type=test control=sequence
//ff:what ParseFile 회귀 — CHECK (x IS NOT NULL)은 NOT NULL이 아니다(레거시는 줄 전체에서 문자열로 찾음)
package postgres

import "testing"

func TestParseFile_CheckNotNull(t *testing.T) {
	sql := "CREATE TABLE t (\n" +
		"  a TEXT CHECK (a IS NOT NULL OR b IS NOT NULL), -- @nullable\n" +
		"  b TEXT NOT NULL\n" +
		");\n"
	tables, diags := ParseFile("t.sql", []byte(sql))
	if len(diags) != 0 {
		t.Fatalf("diags=%v", diags)
	}
	if a := tables[0].Column("a"); a.NotNull {
		t.Errorf("a: NotNull from CHECK expression")
	}
	if b := tables[0].Column("b"); !b.NotNull {
		t.Errorf("b: NOT NULL constraint lost")
	}
	if got := tables[0].Checks[0].Expr; got != "a IS NOT NULL OR b IS NOT NULL" {
		t.Errorf("check expr = %q", got)
	}
}
