//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what kebabName — snake·Pascal·camel·약어를 생성 convert.KebabName처럼
package tgmo

import "testing"

func TestKebabName(t *testing.T) {
	for in, want := range map[string]string{"user_id": "user-id", "UserID": "user-id", "userId": "user-id", "HTTPServer": "http-server", "oauth2Token": "oauth2-token", "id": "id"} {
		if got := kebabName(in); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
}
