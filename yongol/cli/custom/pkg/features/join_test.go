//ff:func feature=features type=test control=sequence
//ff:what join — 최상위 키는 점 없이, 그 아래는 점으로 잇는다
package features

import "testing"

func TestJoin(t *testing.T) {
	if got := join("", "backend"); got != "backend" {
		t.Errorf("root: %q", got)
	}
	if got := join("backend.http[1]", "port"); got != "backend.http[1].port" {
		t.Errorf("nested: %q", got)
	}
}
