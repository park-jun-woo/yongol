//ff:func feature=features type=test control=sequence
//ff:what FTV-011 — A has_many B인데 B belongs_to A가 없으면 찾는다, 짝이 맞거나 tables에 없는 대상은 건너뛴다
package features

import (
	"strings"
	"testing"
)

func TestFt12HasManyPair(t *testing.T) {
	doc := mustParse(t, `tables:
  users:
    name: 사용자
    has_many: [posts, comments, likes]
  posts:
    name: 판매글
    belongs_to: [users]
  comments:
    name: 댓글
`)
	got := ft12HasManyPair(doc)
	expectFindings(t, got, "tables.users.has_many[1]")
	if !strings.Contains(got[0].Message, `table "users" has_many "comments", but "comments" does not belongs_to "users"`) {
		t.Errorf("message: %q", got[0].Message)
	}
	expectFindings(t, ft12HasManyPair(mustParse(t, exampleFeatures())))
}
