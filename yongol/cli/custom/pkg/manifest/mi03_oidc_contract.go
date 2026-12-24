//ff:func feature=manifest type=rule control=sequence
//ff:what mi03OIDCContract — oidc 블록이 있는데 로그인을 받을 HTTP 서버의 계약(openapi)이 선언되지 않았다
package manifest

// mi03OIDCContract finds an oidc block in a project without openapi: the
// provider sends the browser back to an operation of the HTTP server.
func mi03OIDCContract(in *input) []Finding {
	if miBlock(in) == nil || in.e.Has(ControllerOpenAPI) {
		return nil
	}
	return []Finding{{Path: "backend.auth.oidc", Message: "backend.auth.oidc is declared, but backend.controller does not declare openapi, so there is no HTTP server to sign in at"}}
}
