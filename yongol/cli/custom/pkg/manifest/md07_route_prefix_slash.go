//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what md07RoutePrefixSlash — app 블록의 route_prefix가 비지 않았는데 /로 시작하지 않는다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// md07RoutePrefixSlash finds a non-empty app route_prefix not starting with "/".
func md07RoutePrefixSlash(in *input) []Finding {
	var out []Finding
	for _, n := range sortedKeys(in.m.Apps) {
		p := mdApp(in.m.Apps[n]).RoutePrefix
		if !manifestCase(policy.CheckingMFV047, map[string]any{"prefix": p}) {
			continue
		}
		out = append(out, Finding{Path: n + ".route_prefix", Message: "app " + quote(n) + " route_prefix " + quote(p) + " does not start with \"/\""})
	}
	return out
}
