//ff:func feature=generate type=util control=iteration dimension=1
//ff:what apiKeyFor — backend.auth.api_key와 app마다의 OpenAPI에서 API 키 생성 값을 모은다(블록도 Bearer 키 스킴도 없으면 nil, 접두어가 갈리면 오류)
package generate

import (
	"fmt"
	"slices"
	"sort"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// apiKeyFor returns the API key values of the generated backend, nil
// without backend.auth.api_key and without an operation that takes keys as
// bearer tokens. Without the block only those operations take a key, and
// the prefix is theirs: the project has one. The operations and routes are
// sorted.
func apiKeyFor(m *manifest.Manifest, apps []backendApp, module string) (*apiKeyData, error) {
	d := &apiKeyData{Module: module}
	var prefixes []string
	if m.APIKeys() != nil {
		d.Query = apiKeyQuery(m.Backend.Auth)
		prefixes = append(prefixes, m.APIKeys().Prefix)
	}
	for _, a := range httpApps(apps) {
		ops, routes, bearer := keyOpsOf(a.App.OpenAPI.T, a.Eff.RoutePrefix, m.APIKeys() == nil)
		d.Ops, d.Routes = append(d.Ops, ops...), append(d.Routes, routes...)
		prefixes, d.Bearer = append(prefixes, bearer...), d.Bearer || len(bearer) > 0
	}
	slices.Sort(prefixes)
	prefixes = slices.Compact(prefixes)
	if len(prefixes) == 0 {
		return nil, nil
	}
	if len(prefixes) > 1 {
		return nil, fmt.Errorf("API keys have different prefixes %q (bearerFormat of the OpenAPI documents, backend.auth.api_key.prefix); a project has one", prefixes)
	}
	d.Prefix = prefixes[0]
	sort.Slice(d.Ops, func(i, j int) bool { return d.Ops[i].ID < d.Ops[j].ID })
	sort.Slice(d.Routes, func(i, j int) bool { return d.Routes[i].Route < d.Routes[j].Route })
	if !policyFor(m).CSRF {
		d.Routes = nil
	}
	return d, nil
}
