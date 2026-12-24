//ff:func feature=style type=test control=sequence
//ff:what boolInt — 참은 1, 거짓은 0인지 본다
package style

import "testing"

func TestBoolInt(t *testing.T) {
	if got := boolInt(true); got != 1 {
		t.Errorf("boolInt(true) = %d, want 1", got)
	}
	if got := boolInt(false); got != 0 {
		t.Errorf("boolInt(false) = %d, want 0", got)
	}
}
