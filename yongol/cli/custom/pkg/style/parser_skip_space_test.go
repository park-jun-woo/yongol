//ff:func feature=style type=test control=sequence
//ff:what (*parser).skipSpace — 공백·주석을 건너뛰고 문법 토큰이나 끝에서 멈추는지 본다
package style

import "testing"

func TestParserSkipSpace(t *testing.T) {
	p := paParser(" /*x*/ \n a ")
	p.skipSpace()
	if p.i != 3 || p.peek().text != "a" {
		t.Errorf("after skipSpace i=%d at %q, want 3 at \"a\"", p.i, p.peek().text)
	}
	p.skipSpace()
	if p.i != 3 {
		t.Errorf("skipSpace moved past a grammar token: i=%d", p.i)
	}
	p.i = 4
	p.skipSpace()
	if p.i != len(p.toks) {
		t.Errorf("skipSpace at trailing space stopped at %d, want %d", p.i, len(p.toks))
	}
	p.skipSpace()
	if p.i != len(p.toks) {
		t.Errorf("skipSpace at the end moved to %d", p.i)
	}
}
