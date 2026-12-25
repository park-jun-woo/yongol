//ff:func feature=openapi type=rule control=sequence
//ff:what tongmunProblems — operation 하나가 통문 헤더 계약을 어긴 문구들: security: [] 없음, 토큰 종류 선언, X-Tongmun-Email·X-Tongmun-Services의 꼴
package openapi

import "github.com/getkin/kin-openapi/openapi3"

// tongmunProblems says what op, under a path with the parameters shared,
// breaks of the contract of a server behind Tongmun. security: [] is
// written in the operation itself, whatever the document says.
func tongmunProblems(shared openapi3.Parameters, op *openapi3.Operation) []string {
	var out []string
	if op.Security == nil || len(*op.Security) > 0 {
		out = append(out, "does not write security: [], but backend.auth.type tongmun has no token")
	}
	if _, ok := op.Extensions[tokenTypeKey]; ok {
		out = append(out, "has "+tokenTypeKey+", but backend.auth.type tongmun has no token")
	}
	if msg := tongmunHeaderProblem(shared, op.Parameters, "X-Tongmun-Email", true); msg != "" {
		out = append(out, msg)
	}
	if msg := tongmunHeaderProblem(shared, op.Parameters, "X-Tongmun-Services", false); msg != "" {
		out = append(out, msg)
	}
	return out
}
