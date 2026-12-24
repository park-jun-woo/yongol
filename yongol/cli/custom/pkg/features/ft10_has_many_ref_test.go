//ff:func feature=features type=test control=sequence
//ff:what FTV-009 — 테이블 키 순서로 tables에 없는 has_many 대상을 찾는다, 있는 대상과 빈 항목은 건너뛴다
package features

import (
	"strings"
	"testing"
)

func TestFt10HasManyRef(t *testing.T) {
	doc := mustParse(t, `tables:
  users:
    name: 사용자
    has_many: [posts, comments]
  posts:
    name: 판매글
    has_many: ["", likes]
    belongs_to: [nobody]
`)
	got := ft10HasManyRef(doc)
	expectFindings(t, got, "tables.posts.has_many[1]", "tables.users.has_many[1]")
	if !strings.Contains(got[1].Message, `table "users" refers to "comments"`) {
		t.Errorf("message: %q", got[1].Message)
	}
}
