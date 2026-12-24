//ff:func feature=style type=test control=sequence
//ff:what pick — 조건이 참이면 a, 거짓이면 b를 고르는지 본다
package style

import "testing"

func TestPick(t *testing.T) {
	if got := pick(true, 1, 2); got != 1 {
		t.Errorf("pick(true, 1, 2) = %d, want 1", got)
	}
	if got := pick(false, 1, 2); got != 2 {
		t.Errorf("pick(false, 1, 2) = %d, want 2", got)
	}
}
