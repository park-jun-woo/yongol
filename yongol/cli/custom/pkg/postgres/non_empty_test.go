//ff:func feature=postgres type=test control=sequence
//ff:what nonEmpty — 빈 문자열은 nil, 아니면 그 하나만 담은 목록
package postgres

import "testing"

func TestNonEmpty(t *testing.T) {
	if got := nonEmpty(""); got != nil {
		t.Errorf("nonEmpty(\"\") = %#v, want nil", got)
	}
	got := nonEmpty("status")
	if len(got) != 1 || got[0] != "status" {
		t.Errorf("nonEmpty(status) = %#v", got)
	}
}
