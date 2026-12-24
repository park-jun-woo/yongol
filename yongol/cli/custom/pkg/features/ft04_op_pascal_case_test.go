//ff:func feature=features type=test control=sequence
//ff:what FTV-003 — PascalCase가 아닌 op(밑줄, 소문자 시작)를 찾는다, 빈 op와 맞는 op는 건너뛴다
package features

import (
	"strings"
	"testing"
)

func TestFt04OpPascalCase(t *testing.T) {
	doc := mustParse(t, `features:
  - id: a
    ops:
      - op: CreatePost2
      - op: ""
      - op: create_post
  - id: b
    ops:
      - op: listPosts
`)
	got := ft04OpPascalCase(doc)
	expectFindings(t, got, "features[0].ops[2].op", "features[1].ops[0].op")
	if !strings.Contains(got[0].Message, `"create_post"`) {
		t.Errorf("message: %q", got[0].Message)
	}
}
