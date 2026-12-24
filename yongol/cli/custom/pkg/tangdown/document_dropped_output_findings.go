//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what Document.droppedOutputFindings — 사용자 코드 path의 do 함수가 Usage out:을 내는데 do 문장에 출력이 없으면 위반(YGL-005)
package tangdown

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/custom"
)

// droppedOutputFindings reports every do statement of d calling a
// function of the user code package at path whose Funcs Usage has out:
// names while the statement writes no output (해서 {…} 에 쓴다): the
// function's result is thrown away. YGL-005, legacy XSF-46. A function
// without a readable Usage or without out: names is not reported.
func (d *Document) droppedOutputFindings(path string, funcs []custom.Func) []finding {
	byName := map[string]custom.Func{}
	for _, f := range funcs {
		byName[f.Name] = f
	}
	var out []finding
	for _, e := range d.execs() {
		if e.Func == nil {
			continue
		}
		f, ok := byName[e.Func.Name]
		if p, _ := d.seePath(e.Func.Alias); !judge(policy.CheckingYGL005, map[string]any{
			"outputs":  len(f.Out),
			"known":    ok && f.UsageKnown,
			"writes":   len(e.Outputs),
			"package":  p,
			"expected": path,
			"do":       e.Kind == ast.DoExec,
		}) {
			continue
		}
		out = append(out, finding{At: orLine(e.Func.Span, e.Line), Message: fmt.Sprintf("%s returns %v (out: of its Funcs Usage), but the do statement writes no output, so the result is thrown away", execOwner(e), f.Out), Advice: "Write the result to the context (해서 {<out 이름>: 맥락[\"<키>\"]} 에 쓴다) where it is used, or call a function that returns nothing"})
	}
	return out
}
