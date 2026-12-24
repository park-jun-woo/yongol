//ff:func feature=csst type=test control=sequence
//ff:what newInput — 앱 시트 컴포넌트를 싣고, 앱 이름 순으로 사이트 class를 모으며, nil 사이트는 세지 않는다
package csst

import (
	"testing"

	"github.com/park-jun-woo/stml"

	"github.com/park-jun-woo/yongol/pkg/style"
)

func TestNewInput(t *testing.T) {
	site := func(name string) *stml.Site {
		return &stml.Site{Pages: []*stml.Page{{Elements: []*stml.Element{{Attrs: []stml.Attr{{Name: "class", Value: name}}}}}}}
	}
	sheet := &style.Sheet{Components: []style.Component{{Name: "card"}}}
	in := newInput(sheet, map[string]*stml.Site{"z": site("z1"), "": site("a1"), "off": nil})
	if len(in.Components) != 1 || in.Sites != 2 || len(in.Uses) != 2 || in.Uses[0].Name != "a1" || in.Uses[1].App != "z" {
		t.Fatalf("%+v", in)
	}
	if in := newInput(sheet, nil); in.Sites != 0 || in.Uses != nil {
		t.Fatalf("nil sites: %+v", in)
	}
}
