//ff:func feature=huoa type=test control=sequence
//ff:what HUOAL-002 — 인증 정보 없는 보호 op 요청을 알리고, 헤더·401 기대·쿠키 파일의 앞선 공개 2xx 로그인은 넘기되 bearer 파일과 다른 파일의 로그인은 넘기지 않는다
package huoa

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/park-jun-woo/yongol/pkg/openapi"
)

func TestHuoal002NoCredential(t *testing.T) {
	api := map[string]*openapi.Document{"shop": parseAPI(t, testSecureAPI)}
	// a: no sign-in, then a 401 test, then a header: line 1 only.
	a := parseHurl(t, "tests/a.hurl", "GET {{host}}/me\nHTTP 200\nGET {{host}}/me\nHTTP 401\nGET {{host}}/me\nAuthorization: Bearer {{t}}\nHTTP 200\n")
	// b: cookie file; the call before sign-in (line 1) is reported, after it not.
	b := parseHurl(t, "tests/b.hurl", "POST {{host}}/posts\nHTTP 201\nPOST {{host}}/login\nHTTP 200\nGET {{host}}/me\nHTTP 200\n")
	// c: bearer file; a sign-in does not cover a request without the header (line 7).
	c := parseHurl(t, "tests/c.hurl", "POST {{host}}/login\nHTTP 200\nGET {{host}}/me\nAuthorization: Bearer {{t}}\nHTTP 200\nPOST {{host}}/posts\nHTTP 201\n")
	// d: the sign-in of b does not carry over; a failed sign-in signs nothing in.
	d := parseHurl(t, "tests/d.hurl", "POST {{host}}/login\nHTTP 400\nGET {{host}}/me\nHTTP 200\n")
	got := huoal002NoCredential(newInput([]hurl.File{a, b, c, d}, api))
	var at []string
	for _, f := range got {
		at = append(at, posText(f.Pos))
	}
	if s := sprint(at); s != "[tests/a.hurl:1:1 tests/b.hurl:1:1 tests/c.hurl:6:1 tests/d.hurl:3:1]" {
		t.Fatalf("got %s", s)
	}
	if !strings.Contains(got[0].Message, "GetMe (GET /me) needs a token") {
		t.Fatalf("%+v", got[0])
	}
}
