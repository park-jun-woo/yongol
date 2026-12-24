//ff:func feature=tangdown type=test control=sequence
//ff:what hasTangdownSection — 들여 쓴 것까지 `## tangdown:` 머리가 있으면 참, 일반 md·빈 원문은 거짓
package tangdown

import "testing"

func TestHasTangdownSection(t *testing.T) {
	if !hasTangdownSection([]byte("# x\n\n  ## tangdown:주제\n- 이 문서는 `p` 의 `a` 이다\n")) {
		t.Error("indented tangdown header not found")
	}
	if hasTangdownSection([]byte("# README\n\n## 설명\ntangdown:주제 아님\n")) || hasTangdownSection(nil) {
		t.Error("ordinary markdown taken as TANGDOWN")
	}
}
