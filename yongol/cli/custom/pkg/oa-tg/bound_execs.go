//ff:func feature=oatg type=util control=iteration dimension=2
//ff:what boundExecs — operationId 이름의 업무를 가진 문서마다 그 업무의 do 문을 op에 묶어 펼친다(파싱 실패 문서·op 없는 업무는 건너뛴다)
package oatg

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// boundExecs flattens, in document order, the do statements of every
// tangdown:업무 endpoint named after an operationId of byID, bound to that
// operation. Documents that failed to parse and endpoints that name no
// operation are skipped.
func boundExecs(set *tangdown.Set, byID map[string]*operation) []boundExec {
	var out []boundExec
	for _, d := range set.Docs {
		if d == nil || d.AST == nil {
			continue
		}
		for _, ep := range d.AST.Provides {
			out = append(out, endpointExecs(d, byID[ep.Name], ep.Execs)...)
		}
	}
	return out
}
