//ff:func feature=huoa type=test control=sequence
//ff:what needsCredential — 보호 op를 401 아닌 상태로 부르면 참, 공개 op·맞춘 op 없음·401 기대는 거짓
package huoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/park-jun-woo/yongol/pkg/openapi"
)

func TestNeedsCredential(t *testing.T) {
	api := map[string]*openapi.Document{"shop": parseAPI(t, testSecureAPI)}
	src := "GET {{host}}/me\nHTTP 200\nGET {{host}}/me\nHTTP 401\nGET {{host}}/me\nHTTP *\nGET {{host}}/me\nPOST {{host}}/login\nHTTP 200\nGET {{host}}/nowhere\nHTTP 404\n"
	var got []bool
	for _, c := range newInput([]hurl.File{parseHurl(t, "tests/a.hurl", src)}, api).Calls {
		got = append(got, needsCredential(c, false, false))
	}
	if s := sprint(got); s != "[true false true true false false]" {
		t.Fatalf("got %s", s)
	}
}
