//ff:func feature=huoa type=test control=sequence
//ff:what routeMethods — 같은 app·경로의 메서드만 모은다
package huoa

import "testing"

func TestRouteMethods(t *testing.T) {
	ops := testOps(t)
	if got := sprint(routeMethods(ops, &ops[0])); got != "[GET POST]" {
		t.Fatal(got)
	}
	other := operation{App: "admin", Route: "/posts"}
	if got := routeMethods(ops, &other); got != nil {
		t.Fatal(got)
	}
}
