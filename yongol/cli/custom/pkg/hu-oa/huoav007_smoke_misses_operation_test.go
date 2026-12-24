//ff:func feature=huoa type=test control=sequence
//ff:what HUOAV-007 — smoke.hurl이 부르지 않는 operation을 operationId에 알리고, smoke.hurl이 없으면 알리지 않는다
package huoa

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/park-jun-woo/yongol/pkg/openapi"
)

func TestHuoav007SmokeMissesOperation(t *testing.T) {
	src := "GET {{host}}/posts\nHTTP 200\nPOST {{host}}/posts\nHTTP 400\nGET {{host}}/posts/1\nHTTP *\n"
	got := huoav007SmokeMissesOperation(testInput(t, src, testAPI))
	if len(got) != 1 || got[0].Pos.Line != 47 || got[0].Pos.Col != 7 || !strings.Contains(got[0].Message, "LatestPost (GET /posts/latest) is not called by tests/smoke.hurl") {
		t.Fatalf("%+v", got)
	}
	api := map[string]*openapi.Document{"shop": parseAPI(t, testAPI)}
	other := newInput([]hurl.File{parseHurl(t, "tests/scenario.hurl", src)}, api)
	if got := huoav007SmokeMissesOperation(other); got != nil {
		t.Fatalf("no smoke: %+v", got)
	}
}
