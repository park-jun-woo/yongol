//ff:func feature=manifest type=helper control=sequence
//ff:what maCookiePrefixFinding — 쿠키 이름 하나가 __Host-/__Secure- 접두사를 갖는지 본다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// maCookiePrefixFinding checks one declared cookie name for a __Host- or
// __Secure- prefix; an empty name is not declared and yields nothing.
func maCookiePrefixFinding(path, name string) []Finding {
	if !manifestCase(policy.CheckingMFL004, map[string]any{"name": name}) {
		return nil
	}
	return []Finding{{Path: path, Message: "cookie name " + quote(name) + " should start with \"__Host-\" or \"__Secure-\" to keep the browser prefix guarantee"}}
}
