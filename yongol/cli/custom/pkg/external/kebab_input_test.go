//ff:func feature=external type=test control=iteration dimension=1
//ff:what kebabInput 시험 — snake·camel·약어·헤더 이름을 kebab-case로, 남는 것이 없거나 숫자로 시작하면 오류
package external

import "testing"

func TestKebabInput(t *testing.T) {
	for in, want := range map[string]string{
		"customer_id": "customer-id", "userId": "user-id", "UserID": "user-id", "HTTPServer": "http-server",
		"X-Request-ID": "x-request-id", "expand[]": "expand", "page.size": "page-size", "oauth2Token": "oauth2-token",
	} {
		if got, err := kebabInput(in); err != nil || got != want {
			t.Errorf("kebabInput(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "[]", "2fa", "한글"} {
		if got, err := kebabInput(in); err == nil {
			t.Errorf("kebabInput(%q) = %q, want error", in, got)
		}
	}
}
