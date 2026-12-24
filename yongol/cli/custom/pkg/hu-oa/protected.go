//ff:func feature=huoa type=util control=sequence
//ff:what protected — operation의 실효 보안(적었으면 그것, 아니면 문서 전역)이 비어 있지 않으면 참: 생성 서버가 토큰 없이 401로 답하는 op
package huoa

import "github.com/getkin/kin-openapi/openapi3"

// protected reports whether op's effective security requirements, its
// own security when written (even security: []) and the document's
// otherwise, are not empty. It is the test the generator uses (generate
// publicOps): such an operation is answered 401 without a valid token.
func protected(t *openapi3.T, op *openapi3.Operation) bool {
	sec := t.Security
	if op.Security != nil {
		sec = *op.Security
	}
	return len(sec) > 0
}
