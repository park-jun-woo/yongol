//ff:func feature=features type=test control=sequence
//ff:what FTL-007 — 상태를 하나만 적은 테이블을 찾고, 상태가 없거나 빈 맵이거나 둘 이상이면 넘어간다
package features

import (
	"strings"
	"testing"
)

func TestFt29SingleState(t *testing.T) {
	doc := mustParse(t, `tables:
  users:
    name: 사용자
    states: {active: []}
  tags:
    name: 태그
    states: {}
  posts:
    name: 판매글
`)
	got := ft29SingleState(doc)
	expectFindings(t, got, "tables.users.states")
	if !strings.Contains(got[0].Message, `table "users" declares a single state`) {
		t.Errorf("message: %s", got[0].Message)
	}
	expectFindings(t, ft29SingleState(mustParse(t, exampleFeatures())))
}
