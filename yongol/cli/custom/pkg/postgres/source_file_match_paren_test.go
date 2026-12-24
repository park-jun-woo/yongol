//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.matchParen — 중첩 괄호를 건너 짝이 되는 ) 토큰 번호를, 입력이 먼저 끝나면 -1을 돌려주는지
package postgres

import "testing"

func TestSourceFileMatchParen(t *testing.T) {
	cases := []struct {
		name string
		sql  string
		open int
		want int
	}{
		// f ( a ( b ) ) c
		{"nested", "f(a(b)) c", 1, 6},
		{"inner group", "f(a(b)) c", 3, 5},
		{"empty", "()", 0, 1},
		{"unclosed", "f(a(b)", 1, -1},
	}
	for _, tc := range cases {
		f := testFile(t, tc.sql)
		if got := f.matchParen(tc.open); got != tc.want {
			t.Errorf("%s: matchParen(%d) = %d, want %d", tc.name, tc.open, got, tc.want)
		}
	}
}
