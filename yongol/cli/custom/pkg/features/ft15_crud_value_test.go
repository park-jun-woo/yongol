//ff:func feature=features type=test control=sequence
//ff:what FTV-014 — 빈 값·다른 글자·순서가 틀린 CRUD 값을 테이블 키 순서로 찾고, 맞는 값은 넘어간다
package features

import (
	"strings"
	"testing"
)

func TestFt15CRUDValue(t *testing.T) {
	doc := mustParse(t, `features:
  - id: post
    name: 판매글
    ops:
      - op: CreatePost
        path: POST /api/v1/posts
        data: {d: CR, c: RC, b: CRX, a: ""}
`)
	got := ft15CRUDValue(doc)
	expectFindings(t, got, "features[0].ops[0].data.a", "features[0].ops[0].data.b", "features[0].ops[0].data.c")
	if !strings.Contains(got[1].Message, `data b: "CRX" has X`) {
		t.Errorf("message: %s", got[1].Message)
	}
	expectFindings(t, ft15CRUDValue(mustParse(t, exampleFeatures())))
}
