//ff:func feature=ftoa type=test control=sequence
//ff:what opLabel — app과 상관없이 메서드·경로만
package ftoa

import "testing"

func TestOpLabel(t *testing.T) {
	if got := opLabel(operation{Method: "GET", Route: "/a"}); got != "GET /a" {
		t.Errorf("plain: %q", got)
	}
	if got := opLabel(operation{App: "admin", Method: "POST", Route: "/b"}); got != "POST /b" {
		t.Errorf("app: %q", got)
	}
}
