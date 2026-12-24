//ff:func feature=features type=test control=sequence
//ff:what FTL-002 — 부모의 has_many에 짝이 없는 belongs_to를 찾고, 짝이 있거나 부모가 정의되지 않은 것은 넘어간다
package features

import (
	"strings"
	"testing"
)

func TestFt22BelongsToPair(t *testing.T) {
	doc := mustParse(t, `tables:
  users:
    name: 사용자
    has_many: [posts]
  posts:
    name: 판매글
    belongs_to: [users, ghosts]
  comments:
    name: 댓글
    belongs_to: [ghosts, posts]
`)
	got := ft22BelongsToPair(doc)
	expectFindings(t, got, "tables.comments.belongs_to[1]")
	if !strings.Contains(got[0].Message, `table "comments" belongs_to "posts", but "posts" does not has_many "comments"`) {
		t.Errorf("message: %s", got[0].Message)
	}
}
