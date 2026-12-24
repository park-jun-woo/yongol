//ff:func feature=features type=test control=sequence
//ff:what FTV-002 — 경로 변수 이름만 다른 같은 메서드·경로를 찾고 먼저 쓴 op를 알린다, 빈 path와 FTV-004가 거부하는 path는 건너뛴다
package features

import (
	"strings"
	"testing"
)

func TestFt02DuplicateRoute(t *testing.T) {
	doc := mustParse(t, `features:
  - id: a
    ops:
      - op: GetPost
        path: GET /posts/{id}
      - op: Empty
        path: ""
      - op: Bad
        path: get /posts/{id}
      - op: UpdatePost
        path: PUT /posts/{id}
  - id: b
    ops:
      - op: ShowPost
        path: GET /posts/{postId}
`)
	got := ft02DuplicateRoute(doc)
	expectFindings(t, got, "features[1].ops[0].path")
	if !strings.Contains(got[0].Message, `"GET /posts/{postId}"`) || !strings.Contains(got[0].Message, `op "GetPost"`) {
		t.Errorf("message: %q", got[0].Message)
	}
}
