//ff:func feature=openapi type=rule control=iteration dimension=1
//ff:what tongmunHeaderProblem — 통문 헤더 매개변수가 없거나(필수일 때) header·required: true·type string이 아니면 그 문구(괜찮으면 빈 문자열)
package openapi

import (
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// tongmunHeaderProblem judges the parameter name of an operation: its own
// parameters, or else those of its path (shared). Header names have no
// case. Every declaration of the name is a required string header; must
// says that one is needed.
func tongmunHeaderProblem(shared, own openapi3.Parameters, name string, must bool) string {
	for _, params := range []openapi3.Parameters{own, shared} {
		found := false
		for _, ref := range params {
			if ref == nil || ref.Value == nil || !strings.EqualFold(ref.Value.Name, name) {
				continue
			}
			found = true
			p := ref.Value
			if p.In != openapi3.ParameterInHeader || !p.Required || p.Schema == nil || p.Schema.Value == nil || !p.Schema.Value.Type.Is("string") {
				return "declares " + name + " as something other than a header with required: true and a schema of type string"
			}
		}
		if found {
			return ""
		}
	}
	if must {
		return "does not declare the header parameter " + name
	}
	return ""
}
