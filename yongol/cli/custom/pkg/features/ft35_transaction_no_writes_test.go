//ff:func feature=features type=test control=sequence
//ff:what FTL-010 — transaction: false인데 data에 C·U·D가 없는 op(R만, data 없음)를 찾고, 쓰는 op·true·없는 transaction은 넘어간다
package features

import (
	"strings"
	"testing"
)

func TestFt35TransactionNoWrites(t *testing.T) {
	doc := mustParse(t, `features:
  - id: post
    name: 판매글
    ops:
      - op: ListPosts
        path: GET /posts
        data: {posts: R, users: R}
        transaction: false
      - op: Health
        path: GET /health
        transaction: false
      - op: CountView
        path: POST /posts/views
        data: {posts: R, views: C}
        transaction: false
      - op: ShowPost
        path: GET /posts/{id}
        data: {posts: R}
        transaction: true
      - op: FindPost
        path: GET /posts/find
        data: {posts: R}
`)
	got := ft35TransactionNoWrites(doc)
	expectFindings(t, got, "features[0].ops[0].transaction", "features[0].ops[1].transaction")
	if !strings.Contains(got[0].Message, `op "ListPosts" writes transaction: false but its data has no C, U or D`) {
		t.Errorf("message: %s", got[0].Message)
	}
}
