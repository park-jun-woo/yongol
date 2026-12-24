//ff:func feature=features type=test control=sequence
//ff:what FTV-017 — 같은 표시 이름을 쓰는 뒤쪽 테이블들을 키 순서로 찾고, 빈 이름의 되풀이는 넘어간다
package features

import (
	"strings"
	"testing"
)

func TestFt20DuplicateTableName(t *testing.T) {
	doc := mustParse(t, `tables:
  a:
    name: 판매글
  b:
    name: 판매글
  c:
    name: 판매글
  d:
    name: ""
  e:
    name: ""
  f:
    name: 사용자
`)
	got := ft20DuplicateTableName(doc)
	expectFindings(t, got, "tables.b.name", "tables.c.name")
	if !strings.Contains(got[1].Message, `display name "판매글" is also used by table "a"`) {
		t.Errorf("message: %s", got[1].Message)
	}
}
