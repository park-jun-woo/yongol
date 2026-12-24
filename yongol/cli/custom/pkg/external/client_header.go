//ff:func feature=external type=util control=sequence
//ff:what clientHeader — 생성 클라이언트가 스스로 붙이는 헤더 매개변수인지(Accept, Content-Type, Authorization)
package external

import (
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
)

// clientHeader reports whether p is a header the generated client sets
// itself (Accept, Content-Type, Authorization; OpenAPI ignores them as
// parameters too), so it is no input.
func clientHeader(p *openapi3.Parameter) bool {
	if p.In != openapi3.ParameterInHeader {
		return false
	}
	switch http.CanonicalHeaderKey(p.Name) {
	case "Accept", "Content-Type", "Authorization":
		return true
	}
	return false
}
