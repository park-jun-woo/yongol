//ff:func feature=csst type=test control=sequence
//ff:what CSSTV-001 — 앱 시트 컴포넌트에 없는 class 이름만, STML 이름 위치로
package csst

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCsstv001UndeclaredClass(t *testing.T) {
	at := diagnostic.Pos{File: "frontend/home.html", Line: 3, Col: 12}
	in := &input{
		Components: []style.Component{{Name: "card"}},
		Uses:       []classUse{{Name: "card"}, {App: "admin", Name: "panel", Pos: at}},
	}
	got := csstv001UndeclaredClass(in)
	if len(got) != 1 || got[0].Pos != at || got[0].Message != `class "panel" is not a component class of the app's style.css` {
		t.Fatalf("fire: %+v", got)
	}
	in.Components = append(in.Components, style.Component{Name: "panel"})
	if got := csstv001UndeclaredClass(in); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
