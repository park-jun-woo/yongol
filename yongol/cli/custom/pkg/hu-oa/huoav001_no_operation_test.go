//ff:func feature=huoa type=test control=sequence
//ff:what HUOAV-001 — 경로가 없으면 URL에, 메서드가 없으면 메서드에(경로의 메서드를 나열), 404·405 기대와 맞는 요청은 알리지 않는다
package huoa

import (
	"strings"
	"testing"
)

func TestHuoav001NoOperation(t *testing.T) {
	in := testInput(t, "GET {{host}}/post\nHTTP 200\nDELETE {{host}}/posts\nHTTP 204\nGET {{host}}/nope\nHTTP 404\nPUT {{host}}/posts\nHTTP 405\nGET {{host}}/posts\nHTTP 200\n", testAPI)
	got := huoav001NoOperation(in)
	if len(got) != 2 {
		t.Fatalf("%+v", got)
	}
	if got[0].Pos.Line != 1 || got[0].Pos.Col != 5 || !strings.Contains(got[0].Message, "GET /post matches no OpenAPI route") {
		t.Errorf("path: %+v", got[0])
	}
	if got[1].Pos.Line != 3 || got[1].Pos.Col != 1 || !strings.Contains(got[1].Message, "has no DELETE operation (it has GET, POST)") {
		t.Errorf("method: %+v", got[1])
	}
}
