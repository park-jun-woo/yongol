//ff:func feature=style type=test control=sequence
//ff:what indexOf — 바이트 위치가 같은 토큰의 번호를, 없으면 -1을 돌려주는지 본다
package style

import "testing"

func TestIndexOf(t *testing.T) {
	toks := lex([]byte("a b c"))
	if got := indexOf(toks, toks[2]); got != 2 {
		t.Errorf("indexOf(b) = %d, want 2", got)
	}
	if got := indexOf(toks, tok{text: "other", off: 4}); got != 4 {
		t.Errorf("indexOf(off 4) = %d, want 4 (matched by offset)", got)
	}
	if got := indexOf(toks, tok{off: 99}); got != -1 {
		t.Errorf("indexOf(missing) = %d, want -1", got)
	}
	if got := indexOf(nil, tok{}); got != -1 {
		t.Errorf("indexOf(nil) = %d, want -1", got)
	}
}
