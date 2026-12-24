//ff:func feature=features type=test control=sequence
//ff:what FTV-010 — 테이블 키 순서로 tables에 없는 belongs_to 대상을 찾는다, 있는 대상과 빈 항목은 건너뛴다
package features

import (
	"strings"
	"testing"
)

func TestFt11BelongsToRef(t *testing.T) {
	doc := mustParse(t, `tables:
  users:
    name: 사용자
    belongs_to: [teams]
    has_many: [nobody]
  posts:
    name: 판매글
    belongs_to: [users, "", boards]
`)
	got := ft11BelongsToRef(doc)
	expectFindings(t, got, "tables.posts.belongs_to[2]", "tables.users.belongs_to[0]")
	if !strings.Contains(got[0].Message, `table "posts" refers to "boards"`) {
		t.Errorf("message: %q", got[0].Message)
	}
}
