//ff:type feature=generate type=model
//ff:what backendApp — 백엔드에서 app 하나의 생성 값(이름, Go 패키지, OpenAPI op, TANGDOWN 흐름, 구독, 라우트 그룹 설정)
package generate

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// backendApp is one app of the generated backend: its folder name, its Go
// package name (appPkg: internal/api/<Pkg>, internal/tangdown/<Pkg>), its
// parsed SSOTs, the StrictServerInterface operations of its oapi-codegen
// output, the flows of its TANGDOWN documents keyed by Go name, its topic
// subscriptions and its effective manifest settings (route prefix,
// domains, roles).
type backendApp struct {
	Name  string
	Pkg   string
	App   *yongol.App
	Ops   []apiOp
	Flows map[string]flowRef
	Subs  []subscribeData
	Eff   manifest.EffectiveApp
}
