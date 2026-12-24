//ff:func feature=huoa type=test control=sequence
//ff:what HUOAV-004 — 필수 본문 없이 2xx를 기대하면 메서드에 알리고, 4xx 기대·본문·[Form]·필수 아닌 본문은 알리지 않는다
package huoa

import (
	"strings"
	"testing"
)

func TestHuoav004BodyMissing(t *testing.T) {
	src := "POST {{host}}/posts\nHTTP 201\nPOST {{host}}/posts\nHTTP 400\nPOST {{host}}/posts\n[Form]\ntitle: a\nHTTP 201\nGET {{host}}/posts\nHTTP 200\n"
	got := huoav004BodyMissing(testInput(t, src, testAPI))
	if len(got) != 1 || got[0].Pos.Line != 1 || got[0].Pos.Col != 1 || !strings.Contains(got[0].Message, "CreatePost (POST /posts) requires a request body, but this request sends none and expects 201") {
		t.Fatalf("%+v", got)
	}
}
