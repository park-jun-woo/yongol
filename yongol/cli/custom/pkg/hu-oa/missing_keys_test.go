//ff:func feature=huoa type=test control=sequence
//ff:what missingKeys — 본문 키에 없는 required 이름을 순서대로, 자리표시자 키가 있으면 없음
package huoa

import "testing"

func TestMissingKeys(t *testing.T) {
	b := objectBody(testRequest(t, "POST {{host}}/a\n{ \"b\": 1 }\n").Request)
	if got := sprint(missingKeys(b, []string{"a", "b", "c"}, 2)); got != "[a c]" {
		t.Fatal(got)
	}
	b = objectBody(testRequest(t, "POST {{host}}/a\n{ \"{{k}}\": 1 }\n").Request)
	if got := missingKeys(b, []string{"a"}, 2); got != nil {
		t.Fatal(got)
	}
}
