//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what squash — 소문자로, -·_ 뺌
package tgmo

import "testing"

func TestSquash(t *testing.T) {
	for _, s := range []string{"user-id", "user_id", "userId", "UserID"} {
		if got := squash(s); got != "userid" {
			t.Errorf("%s: %s", s, got)
		}
	}
}
