//ff:func feature=features type=test control=sequence
//ff:what FTL-004 — 표시 이름이 테이블 키와 같은 테이블을 찾고, 사람용 이름을 쓴 테이블은 넘어간다
package features

import (
	"strings"
	"testing"
)

func TestFt24PlaceholderName(t *testing.T) {
	doc := mustParse(t, `tables:
  posts:
    name: posts
  users:
    name: 사용자
`)
	got := ft24PlaceholderName(doc)
	expectFindings(t, got, "tables.posts.name")
	if !strings.Contains(got[0].Message, `table "posts" shows its DDL name`) {
		t.Errorf("message: %s", got[0].Message)
	}
}
