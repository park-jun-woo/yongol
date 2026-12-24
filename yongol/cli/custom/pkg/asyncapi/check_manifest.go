//ff:func feature=asyncapi type=rule control=sequence
//ff:what CheckManifest — ws 서버 문서와 manifest의 리스너·인증 선언을 대조(AAMFV-001)
package asyncapi

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// CheckManifest compares the server document doc with the listener
// (backend.ws) and the authentication (backend.auth) of the manifest m.
// A client document opens no listener and is not compared.
func CheckManifest(doc *Document, m *manifest.Manifest) []diagnostic.Diagnostic {
	if !doc.IsServer() {
		return nil
	}
	s, ws := doc.Servers[0], m.Backend.WS
	var out []diagnostic.Diagnostic
	if d, wrong := listenerIssue(s, ws); wrong {
		out = append(out, d)
	}
	certs := slices.ContainsFunc(s.Security, func(x SecurityScheme) bool { return x.Type == "X509" })
	if certs && (ws == nil || ws.TLS == nil || ws.TLS.ClientCAEnv == "") {
		out = append(out, crossIssue(s.SecurityPos, CodeListener, "", "security has X509, but manifest.yaml has no backend.ws.tls.client_ca_env to verify client certificates with", "Write backend.ws.tls.client_ca_env"))
	}
	bearer := slices.ContainsFunc(s.Security, func(x SecurityScheme) bool { return x.Scheme == "bearer" })
	if bearer && m.Backend.Auth == nil {
		out = append(out, crossIssue(s.SecurityPos, CodeListener, "", "security has http bearer, but manifest.yaml has no backend.auth to verify tokens with", "Write backend.auth"))
	}
	if doc.TakesKeys() && m.APIKeys() == nil {
		out = append(out, crossIssue(s.SecurityPos, CodeListener, "", "security has httpApiKey, but manifest.yaml has no backend.auth.api_key to look keys up with", "Write backend.auth.api_key"))
	}
	return out
}
