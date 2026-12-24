//go:build ignore

// 지울 파일: 새 TANGDOWN 구조(사안은 판정만, do 인자·출력은 do 문장, 거절은 error.Response)에서 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=util control=selection
//ff:what gateReject — 판정 대상 종류가 걷어낼 반박에 붙어야 하는 거절 함수(권한→Forbidden, 전이→Conflict)
package tangdown

// gateReject is the reject function the counter cleared by a check of
// kind must carry: Forbidden for a permission, Conflict for a transition.
func gateReject(kind CaseKind) string {
	switch kind {
	case CasePermission:
		return "Forbidden"
	case CaseTransition:
		return "Conflict"
	default:
		return ""
	}
}
