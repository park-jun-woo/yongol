//ff:func feature=manifest type=rule control=sequence
//ff:what ma18FrontendStore — frontend.auth.store가 localStorage/memory가 아니면 발견
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// ma18FrontendStore reports a declared frontend.auth.store other than
// localStorage or memory (MFV-019). A cookie value points at auth mode.
func ma18FrontendStore(in *input) []Finding {
	f := in.m.Frontend
	if f == nil || f.Auth == nil || !manifestCase(policy.CheckingMFV019, map[string]any{"store": f.Auth.Store}) {
		return nil
	}
	msg := "frontend.auth.store " + quote(f.Auth.Store) + " must be localStorage or memory"
	if oneOf(f.Auth.Store, "cookie", "cookies") {
		msg += "; for cookie sessions set backend.auth.mode: cookie instead"
	}
	return []Finding{{Path: "frontend.auth.store", Message: msg}}
}
