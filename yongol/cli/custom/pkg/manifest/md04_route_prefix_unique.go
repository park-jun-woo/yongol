//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what md04RoutePrefixUnique — 두 app이 같은 route_prefix를 쓴다(빈 값도 값). app은 블록을 적은 것과, specs 폴더를 알면 app 폴더 전부(복합에서 OpenAPI 계약이 없는 app은 라우트가 없어 뺀다)
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// md04RoutePrefixUnique finds apps reusing a route_prefix already taken
// by an earlier app in name order. The apps are the declared blocks and,
// when the specs folder is known (Options.Dir), every app folder too: a
// folder without a block has the empty prefix. An empty prefix counts as
// a value. With several contracts an app folder without an OpenAPI
// document has no routes to collide and is left out (noRoutes). The
// finding is at the later app's route_prefix (its block when
// it has none).
func md04RoutePrefixUnique(in *input) []Finding {
	var out []Finding
	first := map[string]string{}
	for _, n := range appNames(in) {
		if noRoutes(in, n) {
			continue
		}
		p := mdApp(in.m.Apps[n]).RoutePrefix
		o := first[p]
		if !manifestCase(policy.CheckingMFV045, map[string]any{"owners": first, "prefix": p}) {
			first[p] = n
			continue
		}
		out = append(out, Finding{Path: n + ".route_prefix", Message: "app " + quote(n) + " uses route_prefix " + quote(p) + " already used by app " + quote(o)})
	}
	return out
}
