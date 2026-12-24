//ff:func feature=asyncapi type=rule control=selection
//ff:what reader.checkScheme — 보안 스킴은 http bearer, 헤더의 httpApiKey, X509만(AAV-006)
package asyncapi

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func (r *reader) checkScheme(n *yaml.Node) {
	kind, scheme, format := find(n, "type").val, find(n, "scheme").val, find(n, "bearerFormat").val
	switch {
	case kind.Value == "httpApiKey" && find(n, "in").val.Value != "header":
		r.report(CodeSecurity, find(n, "in").val, fmt.Sprintf("httpApiKey in %s is not supported", find(n, "in").val.Value), "Write in: header: a key in the URL ends up in logs")
	case kind.Value == "httpApiKey" && !headerName(find(n, "name").val.Value):
		r.report(CodeSecurity, find(n, "name").val, fmt.Sprintf("httpApiKey name %q is not supported", find(n, "name").val.Value), "Name a header of its own, e.g. X-API-Key; Authorization carries the bearer token")
	case kind.Value == "httpApiKey":
		r.checkFields(n, "API key scheme")
	case kind.Value == "http" && scheme.Value != "bearer":
		r.report(CodeSecurity, scheme, fmt.Sprintf("HTTP security scheme %q is not supported", scheme.Value), "Write scheme: bearer")
	case kind.Value == "http" && format != nil && format.Value != "JWT":
		r.report(CodeSecurity, format, fmt.Sprintf("bearerFormat %q is not supported", format.Value), "The bearer token is the JWT of manifest backend.auth: write JWT or leave bearerFormat out")
	case kind.Value == "http" || kind.Value == "X509":
		r.checkFields(n, "security scheme")
	default:
		r.report(CodeSecurity, kind, fmt.Sprintf("security scheme type %q is not supported", kind.Value), "Use type: http with scheme: bearer, type: httpApiKey in a header, or type: X509")
	}
}
