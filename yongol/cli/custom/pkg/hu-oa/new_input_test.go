//ff:func feature=huoa type=test control=sequence
//ff:what newInput — {{host}} 요청만 맞춰 담고, smoke.hurl이 있으면 Smoke, 요청의 operation은 입력의 operation을 가리킨다
package huoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/park-jun-woo/yongol/pkg/openapi"
)

func TestNewInput(t *testing.T) {
	api := map[string]*openapi.Document{"shop": parseAPI(t, testAPI)}
	a := parseHurl(t, "tests/a.hurl", "GET {{host}}/posts\nHTTP 200\nGET http://mock/x\nHTTP 200\n")
	b := parseHurl(t, "tests/SMOKE.hurl", "GET {{host}}/posts/3\nHTTP 200\n")
	in := newInput([]hurl.File{a}, api)
	if in.Smoke || len(in.Calls) != 1 || len(in.Operations) != 4 || in.Calls[0].Op != &in.Operations[0] {
		t.Fatalf("one file: %+v", in)
	}
	in = newInput([]hurl.File{a, b}, api)
	if !in.Smoke || len(in.Paths) != 2 || in.Paths[1] != "tests/SMOKE.hurl" || len(in.Calls) != 2 || in.Calls[1].File != "tests/SMOKE.hurl" || in.Calls[1].Op.ID != "GetPost" {
		t.Fatalf("two files: %+v", in)
	}
}
