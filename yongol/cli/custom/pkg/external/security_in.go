//ff:func feature=external type=util control=selection
//ff:what securityIn — 보안 스킴을 보낼 자리와 이름(apiKey → apikey-header·query·cookie, http bearer·basic, oauth2·openIdConnect → bearer)
package external

import (
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// securityIn is where the client puts the secret of scheme s and under
// which name: apiKey in its header, query or cookie under its name, http
// bearer and basic in Authorization, oauth2 and openIdConnect as a bearer
// token (the token comes from the environment; the client runs no OAuth
// flow). in is "" for a scheme the client cannot send (another http
// scheme, mutualTLS).
func securityIn(s *openapi3.SecurityScheme) (in, key string) {
	switch {
	case s.Type == "apiKey" && (s.In == "header" || s.In == "query" || s.In == "cookie"):
		return "apikey-" + s.In, s.Name
	case s.Type == "http" && strings.EqualFold(s.Scheme, "bearer"):
		return "bearer", "Authorization"
	case s.Type == "http" && strings.EqualFold(s.Scheme, "basic"):
		return "basic", "Authorization"
	case s.Type == "oauth2" || s.Type == "openIdConnect":
		return "bearer", "Authorization"
	}
	return "", ""
}
