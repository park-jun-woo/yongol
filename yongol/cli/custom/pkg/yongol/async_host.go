//ff:func feature=orchestrator type=util control=iteration dimension=1
//ff:what asyncHost — TANGDOWN이 yongol/async로 부르는 생성 패키지의 Funcs(send 오퍼레이션마다 do 하나: to·payload를 받아 sent를 낸다)
package yongol

import (
	"github.com/park-jun-woo/yongol/pkg/asyncapi"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/custom"
)

// asyncHost describes the generated package internal/async/<app> before it
// exists, as custom.ParseDir would read its Funcs.
func asyncHost(doc *asyncapi.Document) custom.Package {
	p := custom.Package{Path: tangdown.PathAsync, Name: "async"}
	for _, o := range doc.Sends() {
		p.Funcs = append(p.Funcs, custom.Func{Name: o.Key, Kind: custom.KindDo, In: []string{"to", "payload"}, Out: []string{"sent"}, UsageKnown: true})
	}
	return p
}
