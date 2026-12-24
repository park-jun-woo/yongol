//ff:func feature=features type=test control=sequence
//ff:what FTV-018 — 테이블 키 순서로 선언되지 않은 상태로 가는 전이를 찾고, 사양 예시는 0
package features

import "testing"

func TestFt26UndefinedNextState(t *testing.T) {
	doc := mustParse(t, `tables:
  users:
    name: 사용자
    states: {active: [gone]}
  posts:
    name: 판매글
    states: {판매중: [예약중], 예약중: [완료]}
`)
	expectFindings(t, ft26UndefinedNextState(doc), "tables.posts.states.예약중[0]", "tables.users.states.active[0]")
	expectFindings(t, ft26UndefinedNextState(mustParse(t, exampleFeatures())))
}
