//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mi01OIDCBlock — oidc 블록에 필수 키가 없거나 issuer가 https 절대 주소가 아니다
package manifest

// mi01OIDCBlock finds an oidc block that could not sign anyone in safely:
// a missing key (none has a default) or an unusable issuer.
func mi01OIDCBlock(in *input) []Finding {
	o := miBlock(in)
	if o == nil {
		return nil
	}
	var out []Finding
	if p := miIssuerProblem(o.Issuer); p != "" {
		out = append(out, Finding{Path: "backend.auth.oidc.issuer", Message: "backend.auth.oidc.issuer " + p})
	}
	for _, v := range miOIDCEnvs(o) {
		if v[1] == "" {
			out = append(out, Finding{Path: "backend.auth.oidc." + v[0], Message: "backend.auth.oidc." + v[0] + " is missing; it names an environment variable and has no default"})
		}
	}
	return out
}
