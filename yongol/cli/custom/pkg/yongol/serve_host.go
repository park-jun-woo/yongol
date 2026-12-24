//ff:func feature=orchestrator type=util control=sequence
//ff:what serveHost — TANGDOWN이 yongol/serve로 부르는 생성 패키지 internal/serve의 Funcs(do Run, 입력·출력 없음)
package yongol

import (
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/custom"
)

// serveHost describes the generated package internal/serve before it
// exists, as custom.ParseDir would read its Funcs: the do Run, without
// inputs or outputs.
func serveHost() custom.Package {
	return custom.Package{
		Path:  tangdown.PathServe,
		Name:  "serve",
		Funcs: []custom.Func{{Name: "Run", Kind: custom.KindDo, UsageKnown: true}},
	}
}
