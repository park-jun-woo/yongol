//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Document.staleResponses — 본문 하나에서, 바뀐 뒤 다시 쓰이지 않은 행 키를 읽는 응답 do
package tangdown

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// staleResponses walks the do statements of one body in order. A row key
// becomes stale when a model do changes its row by id without output
// (Document.changedRow) and fresh again when an output writes the key; a
// tangstd response do reading a stale key is reported once per change.
func (d *Document) staleResponses(execs []ast.Exec) []finding {
	var out []finding
	written, stale := map[string]bool{}, map[string]ast.Exec{}
	for _, e := range execs {
		if k := d.changedRow(e, written); k != "" {
			stale[k] = e
		}
		for _, k := range d.responseReads(e) {
			if c, ok := stale[k]; ok {
				out = append(out, finding{At: stmtSpan(e.Line, e.Col, e.EndLine, e.EndCol), Message: fmt.Sprintf("response reads 맥락[%q], which %s (line %d) changed without writing the result back", k, execOwner(c), c.Line), Advice: fmt.Sprintf("Write the changed row back with 해서 {result: 맥락[%q]} 에 쓴다 on the change, or answer something else", k)})
				delete(stale, k)
			}
		}
		for _, o := range e.Outputs {
			written[o.Key] = true
			delete(stale, o.Key)
		}
	}
	return out
}
