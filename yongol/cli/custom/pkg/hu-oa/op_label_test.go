//ff:func feature=huoa type=test control=sequence
//ff:what opLabel — operationId(메서드 경로), operationId가 없으면 메서드 경로만, app은 붙이지 않는다
package huoa

import "testing"

func TestOpLabel(t *testing.T) {
	if got := opLabel(operation{Method: "GET", Route: "/a", ID: "GetA"}); got != "GetA (GET /a)" {
		t.Fatal(got)
	}
	if got := opLabel(operation{Method: "GET", Route: "/a", App: "admin"}); got != "GET /a" {
		t.Fatal(got)
	}
}
