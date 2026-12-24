//ff:func feature=features type=test control=sequence
//ff:what FTV-015 — snake_case가 아닌 테이블 키를 키 순서로 찾고, snake_case 키는 넘어간다
package features

import (
	"strings"
	"testing"
)

func TestFt18TableKeyFormat(t *testing.T) {
	doc := mustParse(t, `tables:
  post_images:
    name: 판매글 사진
  Posts:
    name: 판매글
  1users:
    name: 사용자
`)
	got := ft18TableKeyFormat(doc)
	expectFindings(t, got, "tables.1users", "tables.Posts")
	if !strings.Contains(got[1].Message, `table "Posts" must be a snake_case`) {
		t.Errorf("message: %s", got[1].Message)
	}
}
