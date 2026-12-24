//ff:func feature=ftmf type=test control=sequence
//ff:what FTMFV-001 — 다른 app의 op를 가리키는 키는 통과하고, 대소문자가 다른 키는 그 키 위치에 진단을 낸다
package ftmf

import "testing"

func TestFTMFV001RateLimitKey(t *testing.T) {
	src := "=== manifest.yaml\nbackend:\n  rate_limit:\n    Login: {rate: 5, period: 1m}\n    listposts: {rate: 9, period: 1m}\n" +
		"=== shop/features.yaml\nfeatures:\n  - id: account\n    name: 계정\n    desc: 로그인한다\n    ops:\n      - op: Login\n        path: POST /login\n        desc: 로그인한다\n        public: true\n" +
		"=== admin/features.yaml\nfeatures:\n  - id: post\n    name: 판매글\n    desc: 판매글을 본다\n    ops:\n      - op: ListPosts\n        path: GET /posts\n        desc: 판매글을 본다\n"
	diags := checkSource(t, src)
	if len(diags) != 1 || diags[0].Code != CodeFTMFV001 || diags[0].Pos.Line != 4 {
		t.Fatalf("diags = %v", diags)
	}
	if got := Check(nil, nil); got != nil {
		t.Errorf("nil manifest: %v", got)
	}
}
