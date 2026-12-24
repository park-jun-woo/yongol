//ff:func feature=manifest type=rule control=sequence
//ff:what mfe03EnabledMissing — frontend.enabled가 적히지 않았다(frontend 블록이 없는 것 포함)
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mfe03EnabledMissing finds a manifest that does not say whether the
// frontend is generated: frontend.enabled is unwritten, or the frontend
// block itself is absent. A backend-only project writes enabled: false.
func mfe03EnabledMissing(in *input) []Finding {
	var enabled *bool
	if in.m.Frontend != nil {
		enabled = in.m.Frontend.Enabled
	}
	if !manifestCase(policy.CheckingMFV058, map[string]any{"enabled": enabled}) {
		return nil
	}
	return []Finding{{Path: "frontend.enabled", Message: "frontend.enabled is not written; write true (frontend generated) or false (backend only, no Style or STML)"}}
}
