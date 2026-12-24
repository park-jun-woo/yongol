//ff:func feature=ftoa type=util control=sequence
//ff:what anonymous — operation의 실효 보안(적었으면 그것, 아니면 문서 전역)이 비었으면 참: 생성기가 토큰 없이 받는 op
package ftoa

import "github.com/getkin/kin-openapi/openapi3"

// anonymous reports whether op's effective security requirements, its own
// security when written (even security: []) and the document's otherwise,
// are empty. That is the test the generator uses to serve an operation
// without a token (generate publicOps). A list holding an empty
// requirement ({}) is not empty: the generator still asks for a token.
func anonymous(t *openapi3.T, op *openapi3.Operation) bool {
	sec := t.Security
	if op.Security != nil {
		sec = *op.Security
	}
	return len(sec) == 0
}
