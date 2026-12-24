//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what objectBody — JSON 객체 본문만 돌려주고 배열·글자·본문 없음은 nil
package huoa

import "testing"

func TestObjectBody(t *testing.T) {
	if b := objectBody(testRequest(t, "POST {{host}}/a\n{ \"x\": 1 }\n").Request); b == nil || len(b.Members) != 1 {
		t.Fatalf("object: %+v", b)
	}
	for _, src := range []string{"POST {{host}}/a\n[ 1, 2 ]\n", "POST {{host}}/a\n\"x\"\n", "POST {{host}}/a\n"} {
		if b := objectBody(testRequest(t, src).Request); b != nil {
			t.Errorf("%q: %+v", src, b)
		}
	}
}
