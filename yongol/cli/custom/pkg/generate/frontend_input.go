//ff:func feature=generate type=util control=sequence
//ff:what frontendInput — 한 app의 react.Input: 사이트, OpenAPI op 표·원문, 패키지 이름, index.html head, frontend.auth, frontend.packages, 그 app의 style.css 원문
package generate

import (
	"os"

	"github.com/park-jun-woo/stml/react"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// frontendInput fills the react generator's input for app a: its STML
// site, how to call each operation of its OpenAPI document (reactOps), the
// document as written, the npm package name (frontendName), the
// index.html head (frontendHead), the frontend.auth decisions (store defaulted by manifest.Resolve), the
// npm packages the components import (frontend.packages) and the app's
// own <app>/style.css as written (nil without one). fs passed yongl
// check, so the files read here were read before.
func frontendInput(fs *yongol.Fullstack, a *yongol.App) (react.Input, error) {
	m := fs.Manifest.Manifest
	api, err := os.ReadFile(a.OpenAPI.File)
	if err != nil {
		return react.Input{}, err
	}
	in := react.Input{Site: a.Frontend, Ops: reactOps(a.OpenAPI.T), OpenAPI: api, Name: frontendName(m), Head: frontendHead(m.Metadata)}
	in.Auth.Store = manifest.Resolve(m).FrontendStore
	if m.Frontend != nil {
		in.Packages = m.Frontend.Packages
	}
	if m.Frontend != nil && m.Frontend.Auth != nil {
		f := m.Frontend.Auth
		in.Auth.TokenField, in.Auth.RefreshField, in.Auth.RefreshOp, in.Auth.RoleField = f.TokenField, f.RefreshField, f.RefreshOp, roleClaimKey(m, f.RoleField)
	}
	if a.Style != nil && a.Style.Shared != nil {
		if in.Style, err = os.ReadFile(a.Style.Shared.File); err != nil {
			return react.Input{}, err
		}
	}
	return in, nil
}
