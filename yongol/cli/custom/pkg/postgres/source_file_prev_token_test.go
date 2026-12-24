//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.prevToken — k번 앞의 가장 가까운 비주석 토큰 번호, 없으면 -1
package postgres

import "testing"

func TestSourceFilePrevToken(t *testing.T) {
	cases := []struct {
		name string
		sql  string
		k    int
		want int
	}{
		{"skips comments", "a /* c */ -- d\nb", 3, 0},
		{"adjacent", "a b", 1, 0},
		{"first token", "a b", 0, -1},
		{"only comments before", "/* c */ a", 1, -1},
	}
	for _, tc := range cases {
		f := testFile(t, tc.sql)
		if got := f.prevToken(tc.k); got != tc.want {
			t.Errorf("%s: prevToken(%d) = %d, want %d", tc.name, tc.k, got, tc.want)
		}
	}
}
