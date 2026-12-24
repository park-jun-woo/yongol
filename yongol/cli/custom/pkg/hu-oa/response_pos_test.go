//ff:func feature=huoa type=test control=sequence
//ff:what responsePos — 상태 키의 위치, 키가 없으면 responses 필드 위치
package huoa

import "testing"

func TestResponsePos(t *testing.T) {
	get := testOps(t)[3].Op
	if p := responsePos(get, "404"); p.Line != 43 || p.Col != 9 {
		t.Fatalf("key: %+v", p)
	}
	if p := responsePos(get, "409"); p.Line != 41 || p.Col != 7 {
		t.Fatalf("missing key: %+v", p)
	}
}
