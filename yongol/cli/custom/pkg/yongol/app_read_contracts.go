//ff:func feature=orchestrator type=parser control=sequence
//ff:what App.readContracts — app 폴더에서 선언된 종류의 계약을 모두 읽는다(복합에서 없는 계약은 건너뛴다: 빠진 것은 MFV-077). asyncapi를 열지 않는 app의 문서는 업무가 클라이언트로 쓸 때만 그 계약으로 읽는다
package yongol

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/opencli"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// readContracts reads the contracts eff declares from the app folder
// <specs>/<name> into a, with their presences. An app may lack an OpenAPI
// document. An app without api/opencli.yaml is OCP-001 when that is the
// one declared contract; with several, each app holds what it needs. An
// AsyncAPI document in a project m that opens none is read as the contract
// of a client when the flows (a.Services) use it as one, and left alone
// otherwise.
func (a *App) readContracts(specs, name string, m *manifest.Manifest, eff *manifest.Effective) []diagnostic.Diagnostic {
	dir := filepath.Join(specs, name)
	var out []diagnostic.Diagnostic
	if eff.Has(manifest.ControllerOpenAPI) {
		a.Presences[KindOpenAPI] = presenceOf(filepath.Join(dir, filepath.FromSlash(manifest.AppOpenAPI)))
		docs, ds := openapi.ParseApps(specs, []string{name})
		a.OpenAPI = docs[name]
		out = append(out, ds...)
	}
	if eff.Has(manifest.ControllerAsyncAPI) {
		out = append(out, a.readAsyncAPI(dir)...)
	}
	if m.AsyncClients() && dialsAsync(a.Services) {
		out = append(out, a.readAsyncClient(dir)...)
	}
	if !eff.Has(manifest.ControllerOpenCLI) {
		return out
	}
	path := filepath.Join(dir, filepath.FromSlash(manifest.AppOpenCLI))
	a.Presences[KindOpenCLI] = presenceOf(path)
	if eff.Mixed() && a.Presences[KindOpenCLI] == SSOTAbsent {
		return out
	}
	doc, ds := opencli.ParseFile(path)
	a.OpenCLI = doc
	return append(out, ds...)
}
