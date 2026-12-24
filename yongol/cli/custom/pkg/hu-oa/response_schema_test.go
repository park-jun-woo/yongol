//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what responseSchema — 기대 상태에 선언한 응답의 JSON 스키마, 응답 줄 없음·HTTP *·미선언 상태·JSON 없는 응답은 nil
package huoa

import "testing"

func TestResponseSchema(t *testing.T) {
	ops := testOps(t)
	at := func(o int, src string) call { return call{Op: &ops[o], Entry: testRequest(t, src)} }
	if s := responseSchema(at(0, "GET {{host}}/posts\nHTTP 200\n")); s == nil || s.Properties["items"] == nil {
		t.Fatalf("200: %+v", s)
	}
	for _, c := range []call{
		at(0, "GET {{host}}/posts\nHTTP *\n"),
		at(0, "GET {{host}}/posts\n"),
		at(0, "GET {{host}}/posts\nHTTP 404\n"),
		at(3, "GET {{host}}/posts/1\nHTTP 200\n"),
	} {
		if s := responseSchema(c); s != nil {
			t.Errorf("%+v: %+v", c.Entry.Response, s)
		}
	}
}
