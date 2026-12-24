//ff:func feature=oatg type=test control=sequence
//ff:what requestSchema — 경로 수준 매개변수·헤더(fold)·본문 속성·배열 본문 body, query는 경로 매개변수와 본문을 빼고, 없으면 nil
package oatg

import "testing"

func TestRequestSchema(t *testing.T) {
	ops := testOps(t)
	create, replace := ops[1], ops[3]
	if s := requestSchema(create, true, "body-text"); schemaType(s) != "string" {
		t.Errorf("body property: %+v", s)
	}
	if s := requestSchema(replace, true, "id"); schemaType(s) != "integer" {
		t.Errorf("path-level id: %+v", s)
	}
	if s := requestSchema(replace, false, "x-request-id"); schemaType(s) != "string" {
		t.Errorf("header: %+v", s)
	}
	if s := requestSchema(replace, true, "body"); schemaType(s) != "array" {
		t.Errorf("array body: %+v", s)
	}
	if requestSchema(replace, false, "id") != nil || requestSchema(create, false, "title") != nil || requestSchema(create, true, "nope") != nil {
		t.Error("none")
	}
}
