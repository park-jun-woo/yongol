//ff:func feature=huoa type=test control=sequence
//ff:what requestSchema — 요청 본문의 JSON 스키마, 본문이 없으면 nil
package huoa

import "testing"

func TestRequestSchema(t *testing.T) {
	ops := testOps(t)
	if s := requestSchema(ops[1].Op); s == nil || s.Properties["title"] == nil {
		t.Fatalf("create: %+v", s)
	}
	if s := requestSchema(ops[0].Op); s != nil {
		t.Fatalf("list: %+v", s)
	}
}
