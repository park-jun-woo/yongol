//ff:type feature=tangdown type=model
//ff:what CheckRef — 흐름 문서가 자원 문서 사안을 판정하는 참조 하나(op, 노드 또는 do 조건, 대상)
package tangdown

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// CheckRef is one use of another document's case in a flow document — a
// cross-document checking node or a do condition `별칭`.`사안`: the
// operation Op checks case Target of the resource document Table. For a
// transition target From and To are its states; this is the label of the
// transition edge.
type CheckRef struct {
	Op     string // subject of the flow document
	Case   string // flow case holding the node; empty for a do condition
	Node   string // checking node; empty for a do condition
	Alias  string
	Table  string // resource document (table key) declaring Target in the services package ".."; empty when the alias is not ".." or no resource document declares it
	Target string
	Kind   CaseKind // empty for a general shared case (Target is not a transition)
	From   string
	To     string
	Pos    diagnostic.Pos
}
