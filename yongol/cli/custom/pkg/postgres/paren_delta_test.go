//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what parenDelta — ( [ 는 +1, ) ] 는 -1, 그 밖의 토큰은 0
package postgres

import "testing"

func TestParenDelta(t *testing.T) {
	// tokens: ( a , ) [ ] ; -- c
	f := testFile(t, "(a,)[]; -- c")
	want := []int{1, 0, 0, -1, 1, -1, 0, 0}
	if len(f.tokens) != len(want) {
		t.Fatalf("got %d tokens, want %d", len(f.tokens), len(want))
	}
	for i, tok := range f.tokens {
		if got := parenDelta(tok); got != want[i] {
			t.Errorf("token %d (%v): parenDelta = %d, want %d", i, tok.Token, got, want[i])
		}
	}
}
