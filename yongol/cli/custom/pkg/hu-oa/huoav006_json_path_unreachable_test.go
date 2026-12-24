//ff:func feature=huoa type=test control=sequence
//ff:what HUOAV-006 — 응답 스키마에서 닿지 않는 jsonpath를 질의에 알리고, 미선언 상태·HTTP *·JSON 없는 응답·짝 없는 요청은 알리지 않는다
package huoa

import (
	"strings"
	"testing"
)

func TestHuoav006JSONPathUnreachable(t *testing.T) {
	src := "GET {{host}}/posts\nHTTP 200\n[Captures]\nid: jsonpath \"$.items[0].id\"\n[Asserts]\njsonpath \"$.total\" == 1\n" +
		"GET {{host}}/posts\nHTTP 404\n[Asserts]\njsonpath \"$.total\" exists\n" +
		"GET {{host}}/posts\nHTTP *\n[Asserts]\njsonpath \"$.total\" exists\n" +
		"GET {{host}}/posts/1\nHTTP 200\n[Asserts]\njsonpath \"$.total\" exists\n" +
		"GET {{host}}/x\nHTTP 200\n[Asserts]\njsonpath \"$.total\" exists\n"
	got := huoav006JSONPathUnreachable(testInput(t, src, testAPI))
	if len(got) != 1 || got[0].Pos.Line != 6 || got[0].Pos.Col != 1 || !strings.Contains(got[0].Message, `jsonpath "$.total" reads a field the 200 response schema of ListPosts (GET /posts) does not have`) {
		t.Fatalf("%+v", got)
	}
}
