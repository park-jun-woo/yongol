//ff:func feature=csst type=test control=sequence
//ff:what CSSTL-002 — @apply 유틸리티에도 구현 글에도 이름 끝으로 나오지 않는 색 토큰만, 토큰 위치로. 초기화·하위 속성·다른 네임스페이스는 넘어가고, 읽은 사이트가 없으면 건너뛴다
package csst

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCsstl002UnusedColor(t *testing.T) {
	at := diagnostic.Pos{File: "style.css", Line: 5, Col: 3}
	in := &input{
		Tokens: []style.Token{
			{Namespace: "color", Key: "*", Reset: true},
			{Namespace: "color", Key: "primary"},
			{Namespace: "color", Key: "ink"},
			{Namespace: "color", Key: "accent", Pos: at},
			{Namespace: "color", Key: "surface"},
			{Namespace: "radius", Key: "lg"},
		},
		Components: []style.Component{{Name: "btn", Utilities: []style.Utility{{Text: "hover:bg-primary/90"}, {Text: "bg-accent-soft"}}}},
		Sources:    []string{`<p className="text-ink">x</p>`, `const s = { color: "var(--color-surface)" }`},
		Sites:      1,
	}
	got := csstl002UnusedColor(in)
	if len(got) != 1 || got[0].Pos != at || got[0].Message != "color token --color-accent is used by no @apply utility and no component implementation" {
		t.Fatalf("fire: %+v", got)
	}
	in.Sites = 0
	if got := csstl002UnusedColor(in); got != nil {
		t.Fatalf("no site: %+v", got)
	}
}
