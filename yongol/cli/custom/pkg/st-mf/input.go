//ff:type feature=stmf type=model
//ff:what input — 규칙이 읽는 것을 펼친 것(manifest, frontend.auth, 역할 어휘, 프런트가 있는 app마다 호출·세션 쓰기)
package stmf

import "github.com/park-jun-woo/yongol/pkg/manifest"

// input is what the rules read: the manifest document (with key
// positions), frontend.auth (zero when absent), the role vocabulary (the
// root roles and the reserved roles) and every app that has an STML site,
// in app name order.
type input struct {
	Manifest *manifest.Document
	Auth     manifest.FrontendAuth
	Roles    map[string]bool
	Apps     []*appSite
}
