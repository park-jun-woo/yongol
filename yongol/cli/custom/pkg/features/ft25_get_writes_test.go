//ff:func feature=features type=test control=sequence
//ff:what FTL-005 — GET op가 C·U·D를 적은 data 항목을 찾고, R만 적은 GET과 GET 아닌 op·잘못된 path는 넘어간다
package features

import (
	"strings"
	"testing"
)

func TestFt25GetWrites(t *testing.T) {
	doc := mustParse(t, `features:
  - id: post
    name: 판매글
    ops:
      - op: ShowPost
        path: GET /api/v1/posts/{id}
        data: {posts: RU, post_images: R}
      - op: CreatePost
        path: POST /api/v1/posts
        data: {posts: C}
      - op: Broken
        path: GET
        data: {posts: D}
`)
	got := ft25GetWrites(doc)
	expectFindings(t, got, "features[0].ops[0].data.posts")
	if !strings.Contains(got[0].Message, `GET op "ShowPost" writes table "posts" (RU)`) {
		t.Errorf("message: %s", got[0].Message)
	}
}
