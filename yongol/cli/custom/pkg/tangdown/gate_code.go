//ff:func feature=tangdown type=util control=sequence
//ff:what gateCode — 다른 문서 판정 종류가 관문에서 거절할 상태 코드(전이 409, 일반 공유 판정은 정하지 않음)
package tangdown

// gateCode is the HTTP status a gate checking a resource case of kind
// defaults to: 409 for a transition and "" (any status) for a general
// shared case. A 403 is not tied to any gate (YGV-024 and the permission
// part of YGV-023 are retired).
func gateCode(kind CaseKind) string {
	if kind == CaseTransition {
		return gateConflict
	}
	return ""
}
