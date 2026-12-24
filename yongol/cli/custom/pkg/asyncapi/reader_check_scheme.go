//ff:func feature=asyncapi type=rule control=selection
//ff:what reader.checkScheme — 보안 스킴은 http bearer와 X509만(AAV-006). httpApiKey는 API 키 단계에서 연다
package asyncapi

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func (r *reader) checkScheme(n *yaml.Node) {
	kind, scheme, format := find(n, "type").val, find(n, "scheme").val, find(n, "bearerFormat").val
	switch {
	case kind.Value == "httpApiKey":
		r.report(CodeSecurity, kind, "security scheme httpApiKey is not supported yet", "It opens together with API keys (manifest backend.auth); use http bearer or X509 until then")
	case kind.Value == "http" && scheme.Value != "bearer":
		r.report(CodeSecurity, scheme, fmt.Sprintf("HTTP security scheme %q is not supported", scheme.Value), "Write scheme: bearer")
	case kind.Value == "http" && format != nil && format.Value != "JWT":
		r.report(CodeSecurity, format, fmt.Sprintf("bearerFormat %q is not supported", format.Value), "The bearer token is the JWT of manifest backend.auth: write JWT or leave bearerFormat out")
	case kind.Value == "http" || kind.Value == "X509":
		r.checkFields(n, "security scheme")
	default:
		r.report(CodeSecurity, kind, fmt.Sprintf("security scheme type %q is not supported", kind.Value), "Use type: http with scheme: bearer, or type: X509")
	}
}
