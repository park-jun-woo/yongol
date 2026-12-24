//ff:func feature=asyncapi type=util control=iteration dimension=2
//ff:what endpointCounts — 흐름 문서가 제공하는 업무 이름마다 개수
package asyncapi

import "github.com/park-jun-woo/yongol/pkg/tangdown"

func endpointCounts(services *tangdown.Set) map[string]int {
	out := map[string]int{}
	for _, d := range services.Docs {
		if d.AST == nil || d.Kind != tangdown.KindFlow {
			continue
		}
		for _, ep := range d.AST.Provides {
			out[ep.Name]++
		}
	}
	return out
}
