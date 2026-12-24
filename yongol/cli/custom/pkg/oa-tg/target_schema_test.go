//ff:func feature=oatg type=test control=iteration dimension=1
//ff:what targetSchema — 답하는 상태의 JSON 스키마, NoContent·상태 0·미선언·JSON 없는 응답은 nil
package oatg

import "testing"

func TestTargetSchema(t *testing.T) {
	ops := testOps(t)
	create := &ops[1]
	if s := targetSchema(answer{Op: create, Func: "JSON", Status: 201}); s == nil || s.Properties["id"] == nil {
		t.Fatal("201")
	}
	if s := targetSchema(answer{Op: create, Func: "JSONStatus", Status: 409}); s == nil || s.Properties["code"] == nil {
		t.Fatal("4XX")
	}
	for _, a := range []answer{
		{Op: create, Func: "NoContent", Status: 204},
		{Op: create, Func: "JSON", Status: 0},
		{Op: create, Func: "JSONStatus", Status: 500},
		{Op: create, Func: "JSONStatus", Status: 202},
	} {
		if targetSchema(a) != nil {
			t.Errorf("%s %d: schema", a.Func, a.Status)
		}
	}
}
