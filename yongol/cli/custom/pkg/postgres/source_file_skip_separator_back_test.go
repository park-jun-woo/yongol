//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.skipSeparatorBack — , ;이면 앞 비주석 토큰으로 물러서고, 그 밖의 토큰이나 앞 토큰이 없으면 그대로
package postgres

import "testing"

func TestSourceFileSkipSeparatorBack(t *testing.T) {
	cases := []struct {
		name string
		sql  string
		i    int
		want int
	}{
		// a /* c */ , b ;
		{"comma past comment", "a /* c */ , b ;", 2, 0},
		{"semicolon", "a /* c */ , b ;", 4, 3},
		{"not a separator", "a /* c */ , b ;", 3, 3},
		{"open paren is not a separator", "( a", 0, 0},
		{"leading comma without previous token", "/* c */ , a", 1, 1},
	}
	for _, tc := range cases {
		f := testFile(t, tc.sql)
		if got := f.skipSeparatorBack(tc.i); got != tc.want {
			t.Errorf("%s: skipSeparatorBack(%d) = %d, want %d", tc.name, tc.i, got, tc.want)
		}
	}
}
