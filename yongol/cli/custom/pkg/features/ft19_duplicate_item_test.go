//ff:func feature=features type=test control=sequence
//ff:what FTV-016 — 테이블마다 has_many·belongs_to·상태별 다음 상태 목록 순서로 되풀이된 항목을 찾는다
package features

import (
	"strings"
	"testing"
)

func TestFt19DuplicateItem(t *testing.T) {
	doc := mustParse(t, `tables:
  users:
    name: 사용자
    has_many: [posts, posts]
  posts:
    name: 판매글
    has_many: [post_images]
    belongs_to: [users, users]
    states: {판매중: [예약중, 거래완료, 예약중], 예약중: [], 거래완료: []}
`)
	got := ft19DuplicateItem(doc)
	expectFindings(t, got, "tables.posts.belongs_to[1]", "tables.posts.states.판매중[2]", "tables.users.has_many[1]")
	if !strings.Contains(got[1].Message, `tables.posts.states.판매중 lists "예약중" twice`) {
		t.Errorf("message: %s", got[1].Message)
	}
	expectFindings(t, ft19DuplicateItem(mustParse(t, exampleFeatures())))
}
