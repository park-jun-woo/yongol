//ff:func feature=huoa type=test control=sequence
//ff:what queryPath — 자리표시자 없는 글자 인자만 경로, 자리표시자·인자 없음은 거짓
package huoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
)

func TestQueryPath(t *testing.T) {
	qs := jsonPathQueries(testRequest(t, "GET {{host}}/a\nHTTP 200\n[Asserts]\njsonpath \"$.a\" exists\njsonpath \"$.{{k}}\" exists\n").Response)
	if p, ok := queryPath(qs[0]); !ok || p != "$.a" {
		t.Fatalf("%q %v", p, ok)
	}
	if _, ok := queryPath(qs[1]); ok {
		t.Fatal("placeholder")
	}
	if _, ok := queryPath(hurl.Query{Type: "jsonpath"}); ok {
		t.Fatal("no argument")
	}
}
