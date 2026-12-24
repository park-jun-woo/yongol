//ff:func feature=csst type=test control=sequence
//ff:what siteClasses — 페이지 다음 레이아웃 순으로 class 이름을 모은다
package csst

import (
	"testing"

	"github.com/park-jun-woo/stml"
)

func TestSiteClasses(t *testing.T) {
	el := func(name string) []*stml.Element {
		return []*stml.Element{{Attrs: []stml.Attr{{Name: "class", Value: name}}}}
	}
	site := &stml.Site{Pages: []*stml.Page{{Elements: el("p")}}, Layouts: []*stml.Layout{{Elements: el("l")}}}
	got := siteClasses("d", site)
	if len(got) != 2 || got[0].Name != "p" || got[1].Name != "l" || got[0].App != "d" {
		t.Fatalf("%+v", got)
	}
	if got := siteClasses("", &stml.Site{}); got != nil {
		t.Fatalf("empty: %+v", got)
	}
}
