//ff:type feature=tangdown type=model
//ff:what Reference — Context 경로 참조 하나(뿌리, 단계, 자리, 위치) — 교차 검사 입력
package tangdown

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Reference is one context path read by a document. Steps[0] is the root
// (current-claim, request, query, client, message, a row key or a do
// output key, GRAMMAR.md).
// Site says where the path was written.
type Reference struct {
	Doc   string // subject of the document
	Kind  Kind   // kind of the document
	Steps []string
	Site  string // "rule", "requires", "ground", "argument"
	Owner string // rule, case, endpoint or called function holding it
	Pos   diagnostic.Pos
}
