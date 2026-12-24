//ff:func feature=oatg type=test control=iteration dimension=1
//ff:what rejectProblem — 미선언 code, JSON 본문 스키마 없는 응답(정확한 상태·default)은 설명을, JSON 본문 있는 응답(NXX)은 ""
package oatg

import (
	"strings"
	"testing"
)

func TestRejectProblem(t *testing.T) {
	ops := testOps(t)
	create, del, replace := &ops[1], &ops[2], &ops[3]
	cases := map[string]reject{
		"error code 500 is not declared by CreatePost (POST /posts) (declared: 201, 202, 4XX)":                  {Op: create, Code: 500},
		"error code 503 is declared by ReplacePost (PUT /posts/{id}) without an application/json body schema":   {Op: replace, Code: 503},
		"error code 200 is declared by DeletePost (DELETE /posts/{id}) without an application/json body schema": {Op: del, Code: 200},
	}
	for want, r := range cases {
		if got := rejectProblem(r); !strings.Contains(got, want) {
			t.Errorf("%q: got %q", want, got)
		}
	}
	if got := rejectProblem(reject{Op: create, Code: 409}); got != "" {
		t.Errorf("4XX with JSON: %q", got)
	}
}
