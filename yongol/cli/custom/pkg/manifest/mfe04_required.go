//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mfe04Required — frontend.enabled: true인데 프런트엔드 대상 키(lang, framework)가 비었다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mfe04Required finds the frontend target keys left empty while
// frontend.enabled is true: lang and framework pick what the frontend
// generator produces, so an enabled frontend names both.
func mfe04Required(in *input) []Finding {
	f := in.m.Frontend
	if f == nil {
		return nil
	}
	var out []Finding
	for _, k := range []struct{ key, got string }{{"lang", f.Lang}, {"framework", f.Framework}} {
		if manifestCase(policy.CheckingMFV059, map[string]any{"value": k.got, "frontend": in.e.Frontend, "enabled": boolOr(f.Enabled, false)}) {
			out = append(out, Finding{Path: "frontend." + k.key, Message: "frontend." + k.key + " is empty while frontend.enabled is true"})
		}
	}
	return out
}
