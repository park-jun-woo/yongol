//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what refReads — op 문서가 읽는 두 단계 request·query 경로(규칙·근거·requires·do 인자 최상위)를 op에 묶는다
package oatg

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// refReads binds every two-step request or query path of set.References
// (rule arguments and grounds, requires, top-level do arguments) read by
// a flow document named after an operationId of byID to that operation.
// Resource documents are shared by many operations and are skipped.
func refReads(set *tangdown.Set, byID map[string]*operation) []read {
	var out []read
	for _, r := range set.References() {
		op := byID[r.Doc]
		if r.Kind != tangdown.KindFlow || op == nil || len(r.Steps) != 2 || !isRequestRoot(r.Steps[0]) {
			continue
		}
		out = append(out, read{Op: op, Root: r.Steps[0], Name: r.Steps[1], Pos: r.Pos})
	}
	return out
}
