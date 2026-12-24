//ff:func feature=tangdown type=test control=sequence
//ff:what firstOrEmpty — 빈 목록은 빈 문자열, 아니면 첫 원소
package tangdown

import "testing"

func TestFirstOrEmpty(t *testing.T) {
	if got := firstOrEmpty(nil); got != "" {
		t.Errorf("firstOrEmpty(nil) = %q", got)
	}
	if got := firstOrEmpty([]string{"a", "b"}); got != "a" {
		t.Errorf("firstOrEmpty = %q, want a", got)
	}
}
