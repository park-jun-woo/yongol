//ff:func feature=features type=test control=sequence
//ff:what requiredOps — 모든 feature의 op마다 빈 op·path·desc를 순서대로 찾는다, 다 적힌 op는 발견 0
package features

import "testing"

func TestRequiredOps(t *testing.T) {
	doc := mustParse(t, `features:
  - id: post
    ops:
      - op: CreatePost
        path: POST /posts
        desc: 올린다
      - path: GET /posts
  - id: account
    ops:
      - op: Signup
        desc: 가입한다
`)
	got := requiredOps(doc)
	expectFindings(t, got, "features[0].ops[1].op", "features[0].ops[1].desc", "features[1].ops[0].path")
	if got[2].Message != "op path is required" {
		t.Errorf("message: %q", got[2].Message)
	}
}
