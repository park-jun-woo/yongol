//ff:func feature=tgpg type=test control=iteration dimension=1
//ff:what kebab — 소문자로 접고 _를 -로
package tgpg

import "testing"

func TestKebab(t *testing.T) {
	for in, want := range map[string]string{"user_sessions": "user-sessions", "Has_Password": "has-password", "id": "id"} {
		if got := kebab(in); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
}
