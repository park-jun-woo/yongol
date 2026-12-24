//go:build ignore

// 지울 파일: 새 TANGDOWN 구조(사안은 판정만, do 인자·출력은 do 문장, 거절은 error.Response)에서 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what gateReject — 권한은 Forbidden, 전이는 Conflict, 그 밖은 빈 값
package tangdown

import "testing"

func TestGateReject(t *testing.T) {
	if got := gateReject(CasePermission); got != "Forbidden" {
		t.Errorf("permission: %q", got)
	}
	if got := gateReject(CaseTransition); got != "Conflict" {
		t.Errorf("transition: %q", got)
	}
	if got := gateReject(""); got != "" {
		t.Errorf("other: %q", got)
	}
}
