//ff:func feature=stmf type=util control=iteration dimension=1
//ff:what newInput — manifest에서 frontend.auth·역할 어휘를, app 이름 순으로 프런트가 있는 app마다 appSite를 모아 input을 만든다
package stmf

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/stml"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// newInput reads frontend.auth and the role vocabulary of the manifest
// and builds one appSite for every app with a site, in app name order.
func newInput(sites map[string]*stml.Site, apis map[string]*openapi.Document, m *manifest.Document) *input {
	in := &input{Manifest: m, Roles: roleSet(m.Manifest)}
	if f := m.Manifest.Frontend; f != nil && f.Auth != nil {
		in.Auth = *f.Auth
	}
	eff := manifest.Resolve(m.Manifest)
	for _, name := range slices.Sorted(maps.Keys(sites)) {
		if sites[name] == nil {
			continue
		}
		in.Apps = append(in.Apps, newAppSite(name, eff.App(name).AuthMode, sites[name], protectedOps(apis[name])))
	}
	return in
}
