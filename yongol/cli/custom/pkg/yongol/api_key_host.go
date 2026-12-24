//ff:func feature=orchestrator type=util control=sequence
//ff:what apiKeyHost — TANGDOWN이 yongol/apikey로 부르는 생성 패키지 internal/apikey의 Funcs(do New: key와 hash를 낸다)
package yongol

import (
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/custom"
)

// apiKeyHost describes the generated package internal/apikey before it
// exists, as custom.ParseDir would read its Funcs.
func apiKeyHost() custom.Package {
	return custom.Package{
		Path:  tangdown.PathAPIKey,
		Name:  "apikey",
		Funcs: []custom.Func{{Name: "New", Kind: custom.KindDo, Out: []string{"key", "hash"}, UsageKnown: true}},
	}
}
