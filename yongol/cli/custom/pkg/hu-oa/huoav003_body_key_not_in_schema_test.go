//ff:func feature=huoa type=test control=sequence
//ff:what HUOAV-003 — 닫힌 요청 스키마에 없는 최상위 키를 키 위치에 알리고, 4xx 기대·자리표시자 키·열린 스키마는 알리지 않는다
package huoa

import (
	"strings"
	"testing"
)

func TestHuoav003BodyKeyNotInSchema(t *testing.T) {
	src := "POST {{host}}/posts\n{ \"title\": \"a\", \"tilte\": \"b\", \"{{k}}\": 1 }\nHTTP 201\nPOST {{host}}/posts\n{ \"x\": 1 }\nHTTP 400\nPOST {{host}}/posts\n{ \"y\": 1 }\n"
	got := huoav003BodyKeyNotInSchema(testInput(t, src, testAPI))
	if len(got) != 2 || got[0].Pos.Line != 2 || got[0].Pos.Col != 17 || !strings.Contains(got[0].Message, `"tilte"`) || got[1].Pos.Line != 8 {
		t.Fatalf("%+v", got)
	}
	open := strings.Replace(testAPI, "              required: [title]\n", "              required: [title]\n              additionalProperties: true\n", 1)
	if got := huoav003BodyKeyNotInSchema(testInput(t, src, open)); len(got) != 0 {
		t.Fatalf("open: %+v", got)
	}
}
