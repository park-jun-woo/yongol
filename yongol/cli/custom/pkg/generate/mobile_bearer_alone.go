//ff:func feature=generate type=util control=iteration dimension=1
//ff:what mobileBearerAlone — 보안 요구 하나가 Authorization: Bearer 토큰(http bearer, oauth2, openIdConnect) 하나로 채워지는지
package generate

import (
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// mobileBearerAlone reports whether req names one scheme and that scheme
// is sent as Authorization: Bearer.
func mobileBearerAlone(schemes openapi3.SecuritySchemes, req openapi3.SecurityRequirement) bool {
	if len(req) != 1 {
		return false
	}
	for name := range req {
		ref := schemes[name]
		if ref == nil || ref.Value == nil {
			return false
		}
		s := ref.Value
		return s.Type == "http" && strings.EqualFold(s.Scheme, "bearer") || s.Type == "oauth2" || s.Type == "openIdConnect"
	}
	return false
}
