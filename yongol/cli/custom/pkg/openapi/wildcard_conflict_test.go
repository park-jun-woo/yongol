//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what wildcardConflict — 같은 앞부분 뒤 같은 자리의 다른 {이름}만 충돌, 고정 마디로 갈리거나 이름만 다른 같은 꼴(OAV-001 몫)은 아님
package openapi

import "testing"

func TestWildcardConflict(t *testing.T) {
	for _, c := range []struct {
		a, b, an, bn string
		ok           bool
	}{
		{"/users/{id}", "/users/{userId}/posts", "id", "userId", true},
		{"/a/{x}/b", "/a/{y}/c", "x", "y", true},
		{"/users/{id}", "/users/{userId}", "id", "userId", false},
		{"/users/{id}", "/users/me", "", "", false},
		{"/users/{id}/posts", "/users/{id}/likes", "", "", false},
		{"/a/{x}.json", "/a/{y}/b", "", "", false},
		{"/a/b/{x}", "/a/c/{y}", "", "", false},
	} {
		an, bn, ok := wildcardConflict(c.a, c.b)
		if ok != c.ok || (ok && (an != c.an || bn != c.bn)) {
			t.Errorf("%s vs %s: got %q %q %v", c.a, c.b, an, bn, ok)
		}
	}
}
