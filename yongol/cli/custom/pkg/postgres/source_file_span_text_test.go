//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.spanText — 토큰 구간의 원문(사이 공백·주석 포함), 빈 구간·끝 밖이면 빈 문자열
package postgres

import "testing"

func TestSourceFileSpanText(t *testing.T) {
	// tokens: 0 SELECT  1 1  2 /* c */  3 ,  4 2
	f := testFile(t, "SELECT 1 /* c */, 2")
	cases := []struct {
		name       string
		from, last int
		want       string
	}{
		{"one token", 0, 0, "SELECT"},
		{"span with comment", 0, 3, "SELECT 1 /* c */,"},
		{"last token", 4, 4, "2"},
		{"last before from", 1, 0, ""},
		{"empty -1", 0, -1, ""},
		{"from past end", 5, 5, ""},
	}
	for _, tc := range cases {
		if got := f.spanText(tc.from, tc.last); got != tc.want {
			t.Errorf("%s: spanText(%d, %d) = %q, want %q", tc.name, tc.from, tc.last, got, tc.want)
		}
	}
}
