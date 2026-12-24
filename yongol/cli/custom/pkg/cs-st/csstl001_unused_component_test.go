//ff:func feature=csst type=test control=sequence
//ff:what CSSTL-001 — 어느 사이트 class도, 컴포넌트 구현 글도 쓰지 않는 컴포넌트만, style.css 선택자 위치로. 낱말 경계가 아니면 안 쓴 것. 읽은 사이트가 없으면 건너뛴다
package csst

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCsstl001UnusedComponent(t *testing.T) {
	at := diagnostic.Pos{File: "style.css", Line: 9, Col: 3}
	in := &input{
		Components: []style.Component{{Name: "card"}, {Name: "badge"}, {Name: "panel", Pos: at}},
		Uses:       []classUse{{App: "admin", Name: "card"}},
		Sources:    []string{`<span className="badge big">x</span>`, `const c = "panel-head panel_x xpanel";`},
		Sites:      2,
	}
	got := csstl001UnusedComponent(in)
	if len(got) != 1 || got[0].Pos != at || got[0].Message != "component class .panel is used by no STML page or layout and named by no component implementation" {
		t.Fatalf("fire: %+v", got)
	}
	in.Sources = append(in.Sources, "cls('panel')")
	if got := csstl001UnusedComponent(in); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
	if got := csstl001UnusedComponent(&input{Components: in.Components}); got != nil {
		t.Fatalf("no site: %+v", got)
	}
}
