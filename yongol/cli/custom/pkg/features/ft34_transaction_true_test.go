//ff:func feature=features type=test control=sequence
//ff:what FTV-024 — transaction: true인 op를 찾고, false인 op와 transaction이 없는 op는 넘어간다
package features

import (
	"strings"
	"testing"
)

func TestFt34TransactionTrue(t *testing.T) {
	doc := mustParse(t, `features:
  - id: post
    name: 판매글
    ops:
      - op: CreatePost
        path: POST /posts
        data: {posts: C}
        transaction: true
      - op: CountView
        path: POST /posts/views
        data: {posts: U}
        transaction: false
      - op: DeletePost
        path: DELETE /posts
        data: {posts: D}
`)
	got := ft34TransactionTrue(doc)
	expectFindings(t, got, "features[0].ops[0].transaction")
	if !strings.Contains(got[0].Message, `op "CreatePost" writes transaction: true`) {
		t.Errorf("message: %s", got[0].Message)
	}
}
