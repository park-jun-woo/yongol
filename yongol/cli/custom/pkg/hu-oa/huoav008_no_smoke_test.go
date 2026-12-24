//ff:func feature=huoa type=test control=sequence
//ff:what HUOAV-008 — smoke.hurl 없이 시험 파일만 있으면 tests 폴더에 알리고, smoke.hurl이 있거나 operation이 없으면 알리지 않는다
package huoa

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/park-jun-woo/yongol/pkg/openapi"
)

func TestHuoav008NoSmoke(t *testing.T) {
	api := map[string]*openapi.Document{"shop": parseAPI(t, testAPI)}
	a := parseHurl(t, "specs/shop/tests/scenario-a.hurl", "GET {{host}}/posts\nHTTP 200\n")
	b := parseHurl(t, "specs/shop/tests/flow/b.hurl", "GET {{host}}/posts\nHTTP 200\n")
	got := huoav008NoSmoke(newInput([]hurl.File{b, a}, api))
	if len(got) != 1 || got[0].Pos.File != "specs/shop/tests" || got[0].Pos.Line != 0 || !strings.Contains(got[0].Message, "none of the 4 OpenAPI operations") {
		t.Fatalf("%+v", got)
	}
	if got := huoav008NoSmoke(testInput(t, "GET {{host}}/posts\nHTTP 200\n", testAPI)); got != nil {
		t.Fatalf("smoke: %+v", got)
	}
	empty := map[string]*openapi.Document{"shop": parseAPI(t, "openapi: 3.1.0\ninfo: {title: shop, version: \"1\"}\npaths: {}\n")}
	if got := huoav008NoSmoke(newInput([]hurl.File{a}, empty)); got != nil {
		t.Fatalf("no operation: %+v", got)
	}
}
