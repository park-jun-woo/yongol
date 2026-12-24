//ff:func feature=manifest type=rule control=sequence
//ff:what ma01AuthMissing — backend.auth가 없다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// ma01AuthMissing finds a backend without auth.
func ma01AuthMissing(in *input) []Finding {
	if !manifestCase(policy.CheckingMFV006, map[string]any{"authDeclared": in.m.Backend.Auth != nil}) {
		return nil
	}
	return []Finding{{Path: "backend.auth", Message: "backend.auth is required for OpenAPI"}}
}
