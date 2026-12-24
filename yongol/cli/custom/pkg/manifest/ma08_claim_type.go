//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what ma08ClaimType — 클레임 타입이 없거나 허용 타입이 아니다
package manifest

// ma08ClaimType finds claims whose type is missing or not allowed.
func ma08ClaimType(in *input) []Finding {
	a := in.m.Backend.Auth
	if a == nil {
		return nil
	}
	var out []Finding
	for _, field := range sortedKeys(a.Claims) {
		if msg := maClaimTypeProblem(a.Claims[field].Type); msg != "" {
			out = append(out, Finding{Path: "backend.auth.claims." + field, Message: "claim " + quote(field) + ": " + msg})
		}
	}
	return out
}
