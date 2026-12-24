//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what caseKindOf — 전이 이름만 가르고 "… 권한"을 비롯한 그 밖의 이름은 빈 값(일반 공유 판정)인지 본다
package tangdown

import "testing"

func TestCaseKindOf(t *testing.T) {
	if got := caseKindOf("draft → published"); got != CaseTransition {
		t.Errorf("transition: got %q", got)
	}
	for _, name := range []string{"읽기 권한", "기타"} {
		if got := caseKindOf(name); got != "" {
			t.Errorf("%q: got %q", name, got)
		}
	}
}
