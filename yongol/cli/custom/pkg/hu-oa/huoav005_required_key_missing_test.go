//ff:func feature=huoa type=test control=sequence
//ff:what HUOAV-005 — 2xx 기대 본문에 required가 빠지면 본문에 알리고, 4xx 기대·자리표시자 키·다 갖춘 본문은 알리지 않는다
package huoa

import (
	"strings"
	"testing"
)

func TestHuoav005RequiredKeyMissing(t *testing.T) {
	src := "POST {{host}}/posts\n{ \"x\": 1 }\nHTTP 201\nPOST {{host}}/posts\n{ }\nHTTP 400\nPOST {{host}}/posts\n{ \"{{k}}\": 1 }\nHTTP 201\nPOST {{host}}/posts\n{ \"title\": \"a\" }\nHTTP 201\n"
	got := huoav005RequiredKeyMissing(testInput(t, src, testAPI))
	if len(got) != 1 || got[0].Pos.Line != 2 || got[0].Pos.Col != 1 || !strings.Contains(got[0].Message, "body leaves out title, required by the request schema of CreatePost (POST /posts), yet expects 201") {
		t.Fatalf("%+v", got)
	}
}
