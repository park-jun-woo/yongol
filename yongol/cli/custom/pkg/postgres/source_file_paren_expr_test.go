//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.parenExpr — offset 이후 첫 괄호 안 원문(바깥 괄호 제외, 안쪽 괄호 유지), 괄호가 없으면 빈 문자열
package postgres

import (
	"strings"
	"testing"
)

func TestSourceFileParenExpr(t *testing.T) {
	sql := "CHECK (a > 0), CONSTRAINT c CHECK ((a) IN (1, 2) /* x */), b int"
	f := testFile(t, sql)
	cases := []struct {
		name   string
		offset int
		want   string
	}{
		{"simple", 0, "a > 0"},
		{"nested groups and comment", strings.Index(sql, "CONSTRAINT"), "(a) IN (1, 2)"},
		{"no paren after offset", strings.Index(sql, "b int"), ""},
	}
	for _, tc := range cases {
		if got := f.parenExpr(tc.offset); got != tc.want {
			t.Errorf("%s: parenExpr(%d) = %q, want %q", tc.name, tc.offset, got, tc.want)
		}
	}
}
