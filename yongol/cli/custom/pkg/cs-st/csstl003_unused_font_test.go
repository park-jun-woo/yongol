//ff:func feature=csst type=test control=sequence
//ff:what CSSTL-003 — font-<키>로 쓰이지 않는 글꼴 모음 토큰만, 토큰 위치로. sans·mono·하위 속성·font-weight는 넘어가고, 읽은 사이트가 없으면 건너뛴다
package csst

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCsstl003UnusedFont(t *testing.T) {
	at := diagnostic.Pos{File: "style.css", Line: 7, Col: 3}
	in := &input{
		Tokens: []style.Token{
			{Namespace: "font", Key: "sans"},
			{Namespace: "font", Key: "mono"},
			{Namespace: "font", Key: "display"},
			{Namespace: "font", Key: "serif", Pos: at},
			{Namespace: "font", Key: "hand"},
			{Namespace: "font", Key: "display", Sub: "font-feature-settings"},
			{Namespace: "font-weight", Key: "bold"},
		},
		Components: []style.Component{{Name: "title", Utilities: []style.Utility{{Text: "md:font-display"}}}},
		Sources:    []string{`const f = "var(--font-hand)"`, `<p className="font-serif-x">x</p>`},
		Sites:      1,
	}
	got := csstl003UnusedFont(in)
	if len(got) != 1 || got[0].Pos != at || got[0].Message != "font token --font-serif is used by no @apply utility and no component implementation" {
		t.Fatalf("fire: %+v", got)
	}
	if got := csstl003UnusedFont(&input{Tokens: in.Tokens}); got != nil {
		t.Fatalf("no site: %+v", got)
	}
}
