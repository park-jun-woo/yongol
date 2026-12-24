//ff:func feature=features type=test control=sequence
//ff:what FTL-006 — 테이블 키 순서로 닿지 않는 상태를 찾고(전이를 모르는 변환 초안은 시작 상태 밖 전부), 사양 예시는 0
package features

import "testing"

func TestFt28UnreachableState(t *testing.T) {
	doc := mustParse(t, `tables:
  users:
    name: 사용자
    states: {active: [], withdrawn: []}
  galleries:
    name: 갤러리
    states: {active: [suspended], suspended: [active]}
  posts:
    name: 판매글
    states: {판매중: [거래완료], 예약중: [거래완료], 거래완료: []}
`)
	expectFindings(t, ft28UnreachableState(doc), "tables.posts.states.예약중", "tables.users.states.withdrawn")
	expectFindings(t, ft28UnreachableState(mustParse(t, exampleFeatures())))
}
