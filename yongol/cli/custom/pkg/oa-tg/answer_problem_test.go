//ff:func feature=oatg type=test control=iteration dimension=1
//ff:what answerProblem — 2xx 없는 JSON, 미선언 상태, JSON 없는 응답에 JSON 본문은 설명을, 맞는 응답은 ""
package oatg

import (
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestAnswerProblem(t *testing.T) {
	ops := testOps(t)
	create, del := &ops[1], &ops[2]
	none := &operation{ID: "X", Method: "GET", Route: "/x", Op: &openapi3.Operation{}}
	cases := map[string]answer{
		"declares no 2xx status": {Op: none, Func: "JSON"},
		"answers 500, which CreatePost (POST /posts) does not declare (declared: 201, 202, 4XX)": {Op: create, Func: "JSONStatus", Status: 500},
		"answers 204, which DeletePost": {Op: del, Func: "NoContent", Status: 204},
		"the 202 response of CreatePost (POST /posts) declares no application/json content": {Op: create, Func: "JSONStatus", Status: 202},
	}
	for want, a := range cases {
		if got := answerProblem(a); !strings.Contains(got, want) {
			t.Errorf("%q: got %q", want, got)
		}
	}
	for _, a := range []answer{{Op: create, Func: "JSON", Status: 201}, {Op: create, Func: "JSONStatus", Status: 409}, {Op: &ops[3], Func: "NoContent", Status: 204}} {
		if got := answerProblem(a); got != "" {
			t.Errorf("%s %d: %q", a.Func, a.Status, got)
		}
	}
}
