//go:build ignore

// 지울 파일: 권한 사안 이름 꼴("… 권한") 구분을 없앴다(2026-12-05 사용자 결정, YGV-017 은퇴). 권한 판정은 tangstd policy 규칙으로 쓰고 이름 끝 글자에 뜻을 두지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what isPermissionName — "… 권한" 꼴이고 머리가 비어 있지 않을 때만 참인지 본다
package tangdown

import "testing"

func TestIsPermissionName(t *testing.T) {
	if !isPermissionName("글 읽기 권한") {
		t.Error("글 읽기 권한 should be a permission name")
	}
	if isPermissionName("글 읽기") {
		t.Error("a name without the suffix is not a permission name")
	}
	if isPermissionName("  권한") || isPermissionName("권한") {
		t.Error("a blank head is not a permission name")
	}
}
