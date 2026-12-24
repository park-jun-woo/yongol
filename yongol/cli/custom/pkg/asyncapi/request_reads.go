//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what requestReads — receive 오퍼레이션마다 그 문서의 판정이 읽는 경로와, 업무가 닿는 do 문장의 인자가 읽는 경로
package asyncapi

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// siteArgument is the tangdown.Reference site of a do argument. Set.
// References lists only the arguments that are a context reference
// themselves, so arguments are read here, at every depth.
const siteArgument = "argument"

func requestReads(doc *Document, services *tangdown.Set) []tangdown.Reference {
	var out []tangdown.Reference
	for _, r := range services.References() {
		if r.Kind == tangdown.KindFlow && r.Site != siteArgument {
			out = append(out, r)
		}
	}
	for _, o := range doc.Receives() {
		for _, e := range services.OpExecs(o.Key) {
			out = append(out, argReads(o.Key, e, e.Exec.Args)...)
		}
	}
	return out
}
