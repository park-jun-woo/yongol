//go:build ignore

// 지울 파일: YGV-030 은퇴(판정 대상 사안은 tangdown 패키지 검사가 TGV-009·TGV-028로 알린다, 2026-12-05 TANGDOWN 패키지 이행). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what Set.resourceCases — 파싱된 자원 문서만 주제별 사안 이름 집합으로 모은다(파싱 실패·흐름 문서 건너뜀)
package tangdown

import (
	"reflect"
	"testing"
)

func TestSetResourceCases(t *testing.T) {
	s := &Set{Docs: []*Document{
		{Path: "services/broken.md", Kind: KindResource},
		mustDoc(t, "services/feat/Op.md", KindFlow, infraChecker()),
		mustDoc(t, "services/things.md", KindResource, infraThings("- `읽기 권한` 의 경우에\n  1. `관리자` 는 일반 규칙이다\n- `쓰기 권한` 의 경우에\n  1. `관리자` 는 일반 규칙이다\n")),
	}}
	want := map[string]map[string]bool{"things": {"읽기 권한": true, "쓰기 권한": true}}
	if got := s.resourceCases(); !reflect.DeepEqual(got, want) {
		t.Errorf("resourceCases = %v, want %v", got, want)
	}
}
