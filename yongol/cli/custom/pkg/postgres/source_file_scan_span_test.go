//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.scanSpan — 깊이 0의 , ) ;·stopOffset·입력 끝에서 멈추고 마지막 비주석 토큰을 돌려주는지
package postgres

import (
	"math"
	"testing"
)

func TestSourceFileScanSpan(t *testing.T) {
	cases := []struct {
		name       string
		sql        string
		from, stop int
		wantLast   int
		wantStop   int
	}{
		// a b , c
		{"comma at depth 0", "a b, c", 0, math.MaxInt, 1, 2},
		// f ( a , b ) /*x*/ , c — inner comma and ")" closing the group do not stop
		{"nested parens and comment", "f(a, b) /* x */ , c", 0, math.MaxInt, 5, 7},
		// a b ) — closing paren of the enclosing list
		{"close paren at depth 0", "a b) c", 0, math.MaxInt, 1, 2},
		{"semicolon", "a; b", 0, math.MaxInt, 0, 1},
		// a [0,1) b [2,3) c [4,5): stop at token starting at offset 2
		{"stop offset", "a b c", 0, 2, 0, 1},
		{"end of input", "a /* x */", 0, math.MaxInt, 0, 2},
		{"empty span", ", a", 0, math.MaxInt, -1, 0},
		{"from past end", "a", 1, math.MaxInt, -1, 1},
	}
	for _, tc := range cases {
		f := testFile(t, tc.sql)
		last, stop := f.scanSpan(tc.from, tc.stop)
		if last != tc.wantLast || stop != tc.wantStop {
			t.Errorf("%s: scanSpan = (%d, %d), want (%d, %d)", tc.name, last, stop, tc.wantLast, tc.wantStop)
		}
	}
}
