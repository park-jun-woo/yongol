//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what commentLine — 주석 토큰의 첫 줄을 표시째로, 줄 끝 \r 없이 돌려주는지
package postgres

import "testing"

func TestCommentLine(t *testing.T) {
	cases := []struct {
		sql  string
		i    int
		want string
	}{
		{"-- name: A :one\nSELECT 1", 0, "-- name: A :one"},
		{"-- a\r\nx", 0, "-- a"},
		{"/* name: A :one */", 0, "/* name: A :one */"},
		{"/* a\r\nb */", 0, "/* a"},
		{"/* a\nb */", 0, "/* a"},
		{"x -- tail", 1, "-- tail"},
	}
	for _, tc := range cases {
		f := testFile(t, tc.sql)
		if got := commentLine(f, f.tokens[tc.i]); got != tc.want {
			t.Errorf("commentLine(%q) = %q, want %q", tc.sql, got, tc.want)
		}
	}
}
