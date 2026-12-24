//ff:func feature=huoa type=test control=sequence
//ff:what bearerFiles — Authorization 헤더를 싣는 {{host}} 요청이 있는 파일만 고른다
package huoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/park-jun-woo/yongol/pkg/openapi"
)

func TestBearerFiles(t *testing.T) {
	api := map[string]*openapi.Document{"shop": parseAPI(t, testSecureAPI)}
	a := parseHurl(t, "tests/a.hurl", "GET {{host}}/me\nAuthorization: Bearer {{token}}\nHTTP 200\n")
	b := parseHurl(t, "tests/b.hurl", "GET {{host}}/me\nCookie: access={{token}}\nHTTP 200\n")
	got := bearerFiles(newInput([]hurl.File{a, b}, api).Calls)
	if len(got) != 1 || !got["tests/a.hurl"] {
		t.Fatalf("%v", got)
	}
}
