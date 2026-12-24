//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what ma10DuplicateClaimKey — 두 클레임 필드가 같은 JSON 키를 쓴다(대소문자 무시)
package manifest

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// ma10DuplicateClaimKey finds claim fields sharing a key; fields are taken in
// sorted order and every field after the first with that key is reported.
// Keys are compared case-insensitively: UserClaim is decoded with
// encoding/json, which matches keys case-insensitively, so "id" and "ID"
// collide too.
func ma10DuplicateClaimKey(in *input) []Finding {
	a := in.m.Backend.Auth
	if a == nil {
		return nil
	}
	var out []Finding
	seen := map[string]string{}
	for _, field := range sortedKeys(a.Claims) {
		key := a.Claims[field].Key
		first := seen[strings.ToLower(key)]
		if !manifestCase(policy.CheckingMFV015, map[string]any{"fields": seen, "key": strings.ToLower(key)}) {
			seen[strings.ToLower(key)] = field
			continue
		}
		out = append(out, Finding{Path: "backend.auth.claims." + field, Message: "claim key " + quote(key) + " is already used by field " + quote(first)})
	}
	return out
}
