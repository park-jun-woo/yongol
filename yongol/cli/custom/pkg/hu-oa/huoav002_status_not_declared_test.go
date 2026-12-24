//ff:func feature=huoa type=test control=sequence
//ff:what HUOAV-002 — 선언하지 않은 기대 상태를 응답 줄에 알리고(선언 목록 포함), 범위·default·HTTP *·짝 없는 요청은 알리지 않는다
package huoa

import (
	"strings"
	"testing"
)

func TestHuoav002StatusNotDeclared(t *testing.T) {
	in := testInput(t, "GET {{host}}/posts/1\nHTTP 401\nPOST {{host}}/posts\nHTTP 422\nGET {{host}}/posts/latest\nHTTP 503\nGET {{host}}/posts\nHTTP *\nGET {{host}}/x\nHTTP 418\n", testAPI)
	got := huoav002StatusNotDeclared(in)
	if len(got) != 1 || got[0].Pos.Line != 2 || !strings.Contains(got[0].Message, "status 401 is not declared by GetPost (GET /posts/{id}) (declared: 200, 404, 500)") {
		t.Fatalf("%+v", got)
	}
}
