//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what msh01CSPPermissive — CSP default-src에 *나 'unsafe-eval'이 있다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// msh01CSPPermissive finds "*" or 'unsafe-eval' in csp.directives["default-src"], one finding per value.
func msh01CSPPermissive(in *input) []Finding {
	sh := in.m.Backend.SecurityHeaders
	if sh == nil || sh.CSP == nil {
		return nil
	}
	var out []Finding
	for _, v := range sh.CSP.Directives["default-src"] {
		if manifestCase(policy.CheckingMFL012, map[string]any{"source": v}) {
			out = append(out, Finding{Path: "backend.security_headers.csp.directives.default-src", Message: "CSP default-src allows " + quote(v) + ", which defeats the policy"})
		}
	}
	return out
}
