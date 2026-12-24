//ff:func feature=features type=util control=iteration dimension=2
//ff:what opRefs — 모든 feature의 op를 원문 순서대로 키 경로와 함께 펼친다
package features

import "fmt"

// opRefs lists every op of every feature in source order.
func opRefs(doc *Document) []opRef {
	var out []opRef
	for i, f := range doc.Features {
		for j, op := range f.Ops {
			out = append(out, opRef{Path: fmt.Sprintf("features[%d].ops[%d]", i, j), Op: op, Feature: f.ID})
		}
	}
	return out
}
