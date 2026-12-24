//ff:type feature=manifest type=model
//ff:what judgment — 검사 한 번의 진단·불변식 판정·꺾인 반박을 모으는 곳
package manifest

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// judgment accumulates the outcome of one Check.
type judgment struct {
	index      map[RuleID]rule
	order      []rule
	src        *Source
	diags      []diagnostic.Diagnostic
	invariants []InvariantVerdict
	suppressed []Suppression
}
