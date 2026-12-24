//ff:func feature=features type=test control=sequence
//ff:what FTV-012 — op data가 tables에 없는 테이블을 쓰면 그 data 항목을 찾고, 있는 테이블은 넘어간다
package features

import (
	"strings"
	"testing"
)

func TestFt13DataTableRef(t *testing.T) {
	doc := mustParse(t, `tables:
  posts:
    name: 판매글
features:
  - id: post
    name: 판매글
    ops:
      - op: CreatePost
        path: POST /api/v1/posts
        data: {posts: C, ghosts: R}
`)
	got := ft13DataTableRef(doc)
	expectFindings(t, got, "features[0].ops[0].data.ghosts")
	if !strings.Contains(got[0].Message, `op "CreatePost" uses table "ghosts"`) {
		t.Errorf("message: %s", got[0].Message)
	}
	expectFindings(t, ft13DataTableRef(mustParse(t, exampleFeatures())))
}
