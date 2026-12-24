//ff:func feature=features type=test control=iteration dimension=1
//ff:what SplitPath — 공백 하나로 메서드와 경로를 나누고, 공백이 없거나 둘 이상이거나 한쪽이 비면 ok=false
package features

import "testing"

func TestSplitPath(t *testing.T) {
	if m, r, ok := SplitPath("POST /api/v1/posts"); !ok || m != "POST" || r != "/api/v1/posts" {
		t.Errorf("valid: %q %q %v", m, r, ok)
	}
	if m, r, ok := SplitPath("get /x"); !ok || m != "get" || r != "/x" {
		t.Errorf("parts are not validated: %q %q %v", m, r, ok)
	}
	for _, bad := range []string{"POST", "POST  /x", " /x", "POST ", "POST /x /y", ""} {
		if m, r, ok := SplitPath(bad); ok || m != "" || r != "" {
			t.Errorf("%q: %q %q %v", bad, m, r, ok)
		}
	}
}
