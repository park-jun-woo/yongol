//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.tokenAt — 오프셋 이후 첫 비주석 토큰 번호, 주석은 건너뛰고 없으면 토큰 수
package postgres

import "testing"

func TestSourceFileTokenAt(t *testing.T) {
	// tokens: 0 "-- c" [0,4)  1 SELECT [5,11)  2 "1" [12,13)  3 "/* x */" [14,21)
	f := testFile(t, "-- c\nSELECT 1 /* x */")
	cases := []struct {
		name         string
		offset, want int
	}{
		{"leading comment skipped", 0, 1},
		{"exact token start", 5, 1},
		{"inside token goes to next", 6, 2},
		{"trailing comment only", 13, 4},
		{"past end", 100, 4},
	}
	for _, tc := range cases {
		if got := f.tokenAt(tc.offset); got != tc.want {
			t.Errorf("%s: tokenAt(%d) = %d, want %d", tc.name, tc.offset, got, tc.want)
		}
	}
}
