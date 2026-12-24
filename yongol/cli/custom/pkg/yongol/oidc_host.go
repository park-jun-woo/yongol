//ff:func feature=orchestrator type=util control=sequence
//ff:what oidcHost — TANGDOWN이 yongol/oidc로 부르는 생성 패키지 internal/oidc의 Funcs(do Start: location, do Finish: code·state → identity)
package yongol

import (
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/custom"
)

// oidcHost describes the generated package internal/oidc before it exists,
// as custom.ParseDir would read its Funcs.
func oidcHost() custom.Package {
	return custom.Package{
		Path: tangdown.PathOIDC,
		Name: "oidc",
		Funcs: []custom.Func{
			{Name: "Start", Kind: custom.KindDo, Out: []string{"location"}, UsageKnown: true},
			{Name: "Finish", Kind: custom.KindDo, In: []string{"code", "state"}, Out: []string{"identity"}, UsageKnown: true},
		},
	}
}
