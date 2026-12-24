//ff:func feature=generate type=util control=iteration dimension=1
//ff:what apiKeyFor — backend.auth.api_key와 app마다의 OpenAPI에서 API 키 생성 값을 모은다(블록이 없으면 nil)
package generate

import (
	"sort"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// apiKeyFor returns the API key values of the generated backend, nil
// without backend.auth.api_key. The operations and routes are sorted.
func apiKeyFor(m *manifest.Manifest, apps []backendApp, module string) *apiKeyData {
	if m.APIKeys() == nil {
		return nil
	}
	d := &apiKeyData{Module: module, Prefix: m.APIKeys().Prefix, Query: apiKeyQuery(m.Backend.Auth)}
	for _, a := range httpApps(apps) {
		ops, routes := keyOpsOf(a.App.OpenAPI.T, a.Eff.RoutePrefix)
		d.Ops, d.Routes = append(d.Ops, ops...), append(d.Routes, routes...)
	}
	sort.Slice(d.Ops, func(i, j int) bool { return d.Ops[i].ID < d.Ops[j].ID })
	sort.Slice(d.Routes, func(i, j int) bool { return d.Routes[i].Route < d.Routes[j].Route })
	if !policyFor(m).CSRF {
		d.Routes = nil
	}
	return d
}
