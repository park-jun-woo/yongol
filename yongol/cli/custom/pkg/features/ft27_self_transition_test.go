//ff:func feature=features type=test control=sequence
//ff:what FTV-019 — 테이블 키 순서로 자기 전이를 찾고, 사양 예시는 0
package features

import "testing"

func TestFt27SelfTransition(t *testing.T) {
	doc := mustParse(t, `tables:
  workflows:
    name: 작업 흐름
    states: {draft: [active], active: [active, archived], archived: []}
  galleries:
    name: 갤러리
    states: {active: [suspended, active], suspended: [active]}
`)
	expectFindings(t, ft27SelfTransition(doc), "tables.galleries.states.active[1]", "tables.workflows.states.active[0]")
	expectFindings(t, ft27SelfTransition(mustParse(t, exampleFeatures())))
}
