//ff:func feature=features type=test control=sequence
//ff:what FTV-004 — "METHOD /경로" 꼴이 아닌 path를 찾고 까닭을 메시지에 싣는다, 빈 path와 맞는 path는 건너뛴다
package features

import (
	"strings"
	"testing"
)

func TestFt05PathFormat(t *testing.T) {
	doc := mustParse(t, `features:
  - id: a
    ops:
      - op: GetPost
        path: GET /posts/{id}
      - op: Empty
        path: ""
      - op: Lower
        path: get /posts
      - op: NoSlash
        path: POST posts
`)
	got := ft05PathFormat(doc)
	expectFindings(t, got, "features[0].ops[2].path", "features[0].ops[3].path")
	if !strings.Contains(got[0].Message, `path "get /posts": method get`) {
		t.Errorf("message 0: %q", got[0].Message)
	}
	if !strings.Contains(got[1].Message, "route must start with /") {
		t.Errorf("message 1: %q", got[1].Message)
	}
}
