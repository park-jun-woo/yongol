//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what observePathProblem — 정적 ASCII 경로는 "", 앞 / 없음·//·점 조각·와일드카드·변수·퍼센트·그 밖의 글자는 까닭
package openapi

import "testing"

func TestObservePathProblem(t *testing.T) {
	for _, p := range []string{"/", "/ws", "/login/", "/a-b_c.d~e/F9", "/.well-known/x", "/a..b", "/..."} {
		if msg := observePathProblem(p); msg != "" {
			t.Errorf("%s: %s", p, msg)
		}
	}
	for _, p := range []string{"", "ws", "//", "/a//b", "/a//", "/.", "/..", "/a/./b", "/a/../b", "/a/..", "/*", "/a/{id}", "/a%2Fb", "/a?b", "/a#b", "/a b", "/가", "/a:b", "/a\n"} {
		if observePathProblem(p) == "" {
			t.Errorf("%q passes", p)
		}
	}
}
