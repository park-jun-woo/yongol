//ff:func feature=asyncapi type=util control=iteration dimension=2
//ff:what requestReads — receive 오퍼레이션마다 그 문서의 필수 줄, 판정에 쓰는 규칙(닿는 문서의 것까지), 업무가 닿는 do 문장의 인자가 읽는 경로
package asyncapi

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// siteArgument and siteRequires are tangdown.Reference sites. Set.
// References lists only the rule and do arguments that are a context
// reference themselves, and only by document, so it gives the 필수다 lines
// here; the arguments are read by operation, at every depth.
const (
	siteArgument = "argument"
	siteRequires = "requires"
)

func requestReads(doc *Document, services *tangdown.Set) []tangdown.Reference {
	var out []tangdown.Reference
	for _, r := range services.References() {
		if r.Kind == tangdown.KindFlow && r.Site == siteRequires {
			out = append(out, r)
		}
	}
	for _, o := range doc.Receives() {
		out = append(out, services.OpRuleReads(o.Key)...)
		for _, e := range services.OpExecs(o.Key) {
			out = append(out, argReads(o.Key, e, e.Exec.Args)...)
		}
	}
	return out
}
