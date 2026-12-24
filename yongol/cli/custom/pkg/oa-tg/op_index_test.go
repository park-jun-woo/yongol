//ff:func feature=oatg type=test control=sequence
//ff:what opIndex — operationId로 찾고, 같은 이름은 앞 것이 이기며, 이름 없는 operation은 빠진다
package oatg

import "testing"

func TestOpIndex(t *testing.T) {
	ops := []operation{{App: "shop", Route: "/a", ID: "GetA"}, {App: "shop", Route: "/b", ID: "GetA"}, {App: "shop", Route: "/x"}}
	got := opIndex(ops)
	if len(got) != 1 || got["GetA"] != &ops[0] {
		t.Fatalf("%+v", got)
	}
}
