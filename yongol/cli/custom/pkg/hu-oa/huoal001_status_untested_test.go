//ff:func feature=huoa type=test control=sequence
//ff:what HUOAL-001 — 부르는 요청이 기대하지 않는 선언 상태를 키에 알리고, 5xx·범위·default·불리지 않는 operation은 알리지 않는다
package huoa

import (
	"strings"
	"testing"
)

func TestHuoal001StatusUntested(t *testing.T) {
	src := "GET {{host}}/posts/1\nHTTP 200\nPOST {{host}}/posts\n{ \"title\": \"a\" }\nHTTP 201\nGET {{host}}/posts/latest\nHTTP 200\n"
	got := huoal001StatusUntested(testInput(t, src, testAPI))
	if len(got) != 1 || got[0].Pos.Line != 43 || got[0].Pos.Col != 9 || !strings.Contains(got[0].Message, "status 404 of GetPost (GET /posts/{id}) is expected by no Hurl request") {
		t.Fatalf("%+v", got)
	}
}
