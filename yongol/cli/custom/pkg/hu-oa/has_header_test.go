//ff:func feature=huoa type=test control=sequence
//ff:what hasHeader — 헤더 이름을 대소문자 없이 견주고, 자리표시자 이름은 맞지 않는다
package huoa

import "testing"

func TestHasHeader(t *testing.T) {
	r := testRequest(t, "GET {{host}}/me\nauthorization: Bearer x\n{{name}}: y\n").Request
	if !hasHeader(r, "Authorization") || hasHeader(r, "Cookie") || hasHeader(r, "name") {
		t.Fatalf("%+v", r.Headers)
	}
}
