//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what md05AuthMode — app 블록의 auth_mode가 cookie·bearer·hybrid가 아니다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// md05AuthMode finds an app auth_mode outside cookie, bearer and hybrid.
func md05AuthMode(in *input) []Finding {
	var out []Finding
	for _, n := range sortedKeys(in.m.Apps) {
		m := mdApp(in.m.Apps[n]).AuthMode
		if !manifestCase(policy.CheckingMFV046, map[string]any{"mode": m}) {
			continue
		}
		out = append(out, Finding{Path: n + ".auth_mode", Message: "app " + quote(n) + " auth_mode " + quote(m) + " is not \"cookie\", \"bearer\" or \"hybrid\""})
	}
	return out
}
