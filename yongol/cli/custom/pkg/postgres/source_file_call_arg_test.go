//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.callArg — 주석을 건너 첫 인자의 첫·끝 토큰과 깊이 0 쉼표로 센 인자 수를 돌려주는지
package postgres

import "testing"

func TestSourceFileCallArg(t *testing.T) {
	cases := []struct {
		name                       string
		sql                        string
		from, closing              int
		wantFirst, wantLast, wantN int
	}{
		// ( )
		{"no argument", "()", 1, 1, -1, -1, 0},
		// ( /*c*/ )
		{"comment only", "(/*c*/)", 1, 2, -1, -1, 0},
		// ( /*c*/ a . b )
		{"one dotted argument after comment", "(/*c*/ a.b)", 1, 5, 2, 4, 1},
		// ( f ( x , y ) , z )
		{"inner comma does not count", "(f(x, y), z)", 1, 9, 1, 6, 2},
		// ( a , b , c )
		{"three arguments", "(a, b, c)", 1, 6, 1, 1, 3},
	}
	for _, tc := range cases {
		f := testFile(t, tc.sql)
		first, last, n := f.callArg(tc.from, tc.closing)
		if first != tc.wantFirst || last != tc.wantLast || n != tc.wantN {
			t.Errorf("%s: callArg = (%d, %d, %d), want (%d, %d, %d)", tc.name, first, last, n, tc.wantFirst, tc.wantLast, tc.wantN)
		}
	}
}
