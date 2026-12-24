//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what isKebab — 소문자 kebab-case만 받고 대문자·밑줄·빈 이름·숫자 시작·하이픈 겹침·끝 하이픈·한글은 거절한다
package tangdown

import "testing"

func TestIsKebab(t *testing.T) {
	cases := map[string]bool{
		"current-claim": true,
		"org-id":        true,
		"v2":            true,
		"a-1":           true,
		"":              false,
		"Org":           false,
		"org_id":        false,
		"1a":            false,
		"a--b":          false,
		"a-":            false,
		"-a":            false,
		"주문":            false,
	}
	for s, want := range cases {
		if got := isKebab(s); got != want {
			t.Errorf("isKebab(%q) = %v, want %v", s, got, want)
		}
	}
}
