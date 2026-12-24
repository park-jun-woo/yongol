//ff:type feature=manifest type=model
//ff:what graph — 규칙 표로 만든 tangine 판정 그래프와 노드 색인
package manifest

import "github.com/tangine/tangine/go/pkg/tangine"

// graph is the judgment graph built from the rules table: one warrant for
// a single (invariant, level) or the reporting priority pass, one counter per graph rule attacking its warrant, one
// except node per exemption condition and per lint waiver, and supersede
// edges between counters.
type graph struct {
	g        *tangine.Graph
	warrants map[node]*tangine.Rule
	counters map[RuleID]*tangine.Rule
	excepts  map[Cond]*tangine.Rule
}
