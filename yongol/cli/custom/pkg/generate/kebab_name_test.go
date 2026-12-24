//ff:func feature=generate type=test control=iteration dimension=1
//ff:what kebabName 시험 — 밑줄·대문자·약어·숫자·공백
package generate

import "testing"

func TestKebabName(t *testing.T) {
	for in, want := range map[string]string{
		"id": "id", "user_id": "user-id", "UserID": "user-id", "userId": "user-id",
		"HTTPServer": "http-server", "Oauth2Token": "oauth2-token", "a b": "a-b", "already-kebab": "already-kebab", "SID": "sid", "x_Y": "x-y",
	} {
		if got := kebabName(in); got != want {
			t.Errorf("kebabName(%q) = %q, want %q", in, got, want)
		}
	}
}
