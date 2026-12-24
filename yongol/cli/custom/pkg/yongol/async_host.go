//ff:func feature=orchestrator type=util control=iteration dimension=1
//ff:what asyncHost — TANGDOWN이 yongol/async로 부르는 생성 패키지의 Funcs(send 오퍼레이션마다 do 하나. 서버는 to·payload를 받아 sent를, 클라이언트는 payload를 받아 frame을 낸다. 클라이언트는 Frames도 있다)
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
	in, out := []string{"to", "payload"}, []string{"sent"}
	if doc.IsSocketClient() {
		in, out = []string{"payload"}, []string{"frame"}
		p.Funcs = append(p.Funcs, custom.Func{Name: "Frames", Kind: custom.KindDo, In: []string{"address"}, Out: []string{"receive", "send"}, UsageKnown: true})
	}
	for _, o := range doc.Sends() {
		p.Funcs = append(p.Funcs, custom.Func{Name: o.Key, Kind: custom.KindDo, In: in, Out: out, UsageKnown: true})
	}
	return p
}
