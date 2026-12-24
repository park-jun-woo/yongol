//ff:func feature=csst type=test control=sequence
//ff:what elementClasses — 펼친 요소 목록의 class 토큰을 문서 순으로, 토큰 위치와 앱을 붙여
package csst

import (
	"testing"

	"github.com/park-jun-woo/stml"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestElementClasses(t *testing.T) {
	at := diagnostic.Pos{File: "f", Line: 3, Col: 10}
	outer := &stml.Element{Attrs: []stml.Attr{{Name: "class", Value: "a", ValuePos: at}}}
	inner := &stml.Element{Attrs: []stml.Attr{{Name: "id"}, {Name: "class", Value: " b\n  c", ValuePos: at}}}
	got := elementClasses("admin", []*stml.Element{outer, inner, {}})
	want := []classUse{
		{App: "admin", Name: "a", Pos: diagnostic.Pos{File: "f", Line: 3, Col: 10}},
		{App: "admin", Name: "b", Pos: diagnostic.Pos{File: "f", Line: 3, Col: 11}},
		{App: "admin", Name: "c", Pos: diagnostic.Pos{File: "f", Line: 4, Col: 3}},
	}
	if len(got) != len(want) {
		t.Fatalf("%+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%d: %+v", i, got[i])
		}
	}
	if got := elementClasses("", nil); got != nil {
		t.Fatalf("nil: %+v", got)
	}
}
