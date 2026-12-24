//ff:func feature=stoa type=test control=sequence
//ff:what newInput — 사이트와 문서가 다 있는 app만 펼친다(nil 사이트·nil 문서·모델 없는 문서는 건너뛴다)
package stoa

import (
	"testing"

	"github.com/park-jun-woo/stml"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

func TestNewInput(t *testing.T) {
	site, _ := parseSite(t, "<main data-route=\"/\">\n  <section data-fetch=\"ListPosts\" data-out='ctx[\"posts\"]'></section>\n</main>\n")
	doc := parseAPI(t, fixtureAPI)
	in := newInput(
		map[string]*stml.Site{"a": site, "b": site, "c": nil, "d": site},
		map[string]*openapi.Document{"a": doc, "b": &openapi.Document{}, "c": doc},
	)
	if len(in.Ops) != 6 || len(in.Calls) != 1 || in.Calls[0].Scope.App != "a" {
		t.Fatalf("%d ops, calls %+v", len(in.Ops), in.Calls)
	}
	if in := newInput(nil, nil); in.Ops == nil || in.Calls != nil {
		t.Fatalf("empty: %+v", in)
	}
}
