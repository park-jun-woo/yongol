//ff:func feature=features type=util control=iteration dimension=2
//ff:what publishRefs — 모든 op의 발행을 원문 순서로 펼친다
package features

import "fmt"

// publishRefs lists every publish of every op in source order.
func publishRefs(doc *Document) []publishRef {
	var out []publishRef
	for _, r := range opRefs(doc) {
		for k, p := range r.Op.Publish {
			out = append(out, publishRef{Path: fmt.Sprintf("%s.publish[%d]", r.Path, k), Publish: p, Op: r.Op.OperationID})
		}
	}
	return out
}
