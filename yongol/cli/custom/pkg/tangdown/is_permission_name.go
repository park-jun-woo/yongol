//go:build ignore

// 지울 파일: 권한 사안 이름 꼴("… 권한") 구분을 없앴다(2026-12-05 사용자 결정, YGV-017 은퇴). 권한 판정은 tangstd policy 규칙으로 쓰고 이름 끝 글자에 뜻을 두지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=util control=sequence
//ff:what isPermissionName — 사안 이름이 권한 꼴("… 권한")인가
package tangdown

import "strings"

// permissionSuffix ends every permission case name.
const permissionSuffix = " 권한"

// isPermissionName reports whether a case name has the permission form:
// a non-blank head followed by " 권한".
func isPermissionName(name string) bool {
	head, ok := strings.CutSuffix(name, permissionSuffix)
	return ok && strings.TrimSpace(head) != ""
}
