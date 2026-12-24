//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what ma11ClaimFieldName — 클레임 필드 이름이 Go 공개 식별자가 아니다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// ma11ClaimFieldName finds claim field names that are not exported Go identifiers.
func ma11ClaimFieldName(in *input) []Finding {
	a := in.m.Backend.Auth
	if a == nil {
		return nil
	}
	var out []Finding
	for _, field := range sortedKeys(a.Claims) {
		if !manifestCase(policy.CheckingMFV016, map[string]any{"field": field}) {
			out = append(out, Finding{Path: "backend.auth.claims." + field, Message: "claim field " + quote(field) + " is not an exported Go identifier ([A-Z][A-Za-z0-9_]*)"})
		}
	}
	return out
}
