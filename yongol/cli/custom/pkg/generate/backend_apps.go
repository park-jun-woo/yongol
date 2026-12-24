//ff:func feature=generate type=util control=iteration dimension=1
//ff:what backendApps — 선언한 계약 문서가 있는 app의 Go 패키지·유효 설정. 선언한 계약의 문서가 하나도 없거나 패키지 이름이 겹치면 오류
package generate

import (
	"fmt"
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/expression"
)

// backendApps lists, in name order, the apps of fs the backend serves:
// those with a document of a declared contract (an app without one is
// left out), each with its Go package name (appPkg) and its effective
// manifest settings eff.App. A declared contract no app has, or two apps
// with the same Go package name (a-b and ab), is an error. So is a project
// whose AsyncAPI documents all declare an outside broker and that has no
// other contract: nothing would start its backend.
func backendApps(fs *yongol.Fullstack, eff *manifest.Effective) ([]backendApp, error) {
	var out []backendApp
	owner := map[string]string{} // Go package name → app
	for _, name := range slices.Sorted(maps.Keys(fs.Apps)) {
		a := fs.Apps[name]
		if a == nil || a.OpenCLI == nil && a.AsyncAPI == nil && (a.OpenAPI == nil || a.OpenAPI.T == nil) {
			continue
		}
		pkg := appPkg(name)
		duplicate, _ := expression.HasKey(nil, tangine.Backing{
			tangine.InSpec{Name: "value", Value: owner},
			tangine.InSpec{Name: "key", Value: pkg},
		})
		if duplicate > 0 {
			other := owner[pkg]
			return nil, fmt.Errorf("backend: apps %q and %q have the same Go package name %q", other, name, pkg)
		}
		owner[pkg] = name
		out = append(out, backendApp{Name: name, Pkg: pkg, App: a, Eff: eff.App(name)})
	}
	if eff.Has(manifest.ControllerOpenCLI) && len(cliApps(out)) == 0 {
		return nil, fmt.Errorf("backend: no app with an OpenCLI document (<app>/api/opencli.yaml) to generate from")
	}
	if eff.Has(manifest.ControllerOpenAPI) && len(httpApps(out)) == 0 {
		return nil, fmt.Errorf("backend: no app with an OpenAPI document (<app>/api/openapi.yaml) to generate from")
	}
	if eff.Has(manifest.ControllerAsyncAPI) && !slices.ContainsFunc(out, func(a backendApp) bool { return a.App.AsyncAPI != nil }) {
		return nil, fmt.Errorf("backend: no app with an AsyncAPI document (<app>/api/asyncapi.yaml) to generate from")
	}
	if len(cliApps(out))+len(httpApps(out))+len(wsApps(out)) == 0 {
		return nil, fmt.Errorf("backend: no command and no server to generate: every AsyncAPI document declares an outside broker")
	}
	return out, nil
}
