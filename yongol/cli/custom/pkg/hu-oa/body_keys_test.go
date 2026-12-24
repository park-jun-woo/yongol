//ff:func feature=huoa type=test control=sequence
//ff:what bodyKeys — 최상위 키 집합, 자리표시자 키가 있으면 거짓
package huoa

import "testing"

func TestBodyKeys(t *testing.T) {
	b := objectBody(testRequest(t, "POST {{host}}/a\n{ \"x\": 1, \"y\": { \"z\": 2 } }\n").Request)
	if keys, ok := bodyKeys(b); !ok || len(keys) != 2 || !keys["x"] || !keys["y"] {
		t.Fatalf("%v %v", keys, ok)
	}
	b = objectBody(testRequest(t, "POST {{host}}/a\n{ \"{{k}}\": 1 }\n").Request)
	if _, ok := bodyKeys(b); ok {
		t.Fatal("placeholder key")
	}
}
