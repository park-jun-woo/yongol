//ff:func feature=style type=test control=sequence
//ff:what (*parser).peek — 현재 토큰을, 다 읽었으면 원문 끝 위치의 ErrorToken을 돌려주는지 본다
package style

import (
	"testing"

	"github.com/tdewolff/parse/v2/css"
)

func TestParserPeek(t *testing.T) {
	p := paParser("a b")
	if got := p.peek(); got.tt != css.IdentToken || got.text != "a" || got.off != 0 || p.i != 0 {
		t.Errorf("peek at 0 = %+v, i=%d", got, p.i)
	}
	p.i = 2
	if got := p.peek(); got.text != "b" || got.off != 2 {
		t.Errorf("peek at 2 = %+v", got)
	}
	p.i = 3
	if got := p.peek(); got.tt != css.ErrorToken || got.off != 3 || got.text != "" {
		t.Errorf("peek at end = %+v, want ErrorToken at 3", got)
	}
	if got := paParser("").peek(); got.tt != css.ErrorToken || got.off != 0 {
		t.Errorf("peek of empty source = %+v", got)
	}
}
