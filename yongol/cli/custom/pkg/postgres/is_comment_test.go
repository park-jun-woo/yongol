//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what isComment — -- 주석과 /* */ 주석만 주석 토큰으로 본다
package postgres

import "testing"

func TestIsComment(t *testing.T) {
	f := testFile(t, "-- a\n/* b */ SELECT")
	want := []bool{true, true, false}
	for i, tok := range f.tokens {
		if got := isComment(tok); got != want[i] {
			t.Errorf("token %d: got %v want %v", i, got, want[i])
		}
	}
}
