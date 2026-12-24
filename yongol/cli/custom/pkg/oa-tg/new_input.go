//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what newInput — OpenAPI operation과 op 문서의 응답 do·거절 do·request·query 읽기, op 업무, 모든 문서의 request·query 읽기를 규칙 입력으로 펼친다
package oatg

import (
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// newInput flattens apis and set into the rule input: the operations of
// the app, the response dos, rejection dos and request/query reads of
// every operation document, bound to its operation, the endpoints named
// after an operation, and the request/query reads of every document.
func newInput(set *tangdown.Set, apis map[string]*openapi.Document) *input {
	in := &input{Operations: operations(apis)}
	byID := opIndex(in.Operations)
	in.Reads = refReads(set, byID)
	in.Endpoints = endpoints(set, byID)
	in.Uses = uses(set, byID)
	for _, b := range boundExecs(set, byID) {
		if a, ok := answerOf(b); ok {
			in.Answers = append(in.Answers, a)
		}
		if r, ok := rejectOf(b); ok {
			in.Rejects = append(in.Rejects, r)
		}
		in.Reads = append(in.Reads, nestedReads(b)...)
	}
	return in
}
