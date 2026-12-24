//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what execUsageFindings — do 문장의 인자 이름이 Usage in:에(in: 와일드카드 "*"면 아무 이름), 출력 이름이 out:에 없으면 위반
package tangdown

import (
	"fmt"
	"slices"

	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/custom"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// execUsageFindings checks the names of the do statement e against the
// Usage of f, its Funcs entry: every argument name is an `in:` name and
// every output name an `out:` name. A missing input may be optional
// (tangine.OptArg), so it is not reported. A Usage whose in: is the
// wildcard "*" (tangine.WildcardName, such as tangstd response.JSON)
// takes any argument name, so only the output names are checked. An
// unknown Usage (TSV-009, or no entry) is not checked.
func execUsageFindings(e ast.Exec, f custom.Func) []finding {
	if !f.UsageKnown {
		return nil
	}
	var out []finding
	anyIn := slices.Contains(f.In, tangine.WildcardName)
	for _, a := range e.Args {
		if judge(policy.CheckingYGV034, map[string]any{"wildcard": anyIn, "input": slices.Contains(f.In, a.Name)}) {
			out = append(out, finding{At: orLine(a.NameSpan, e.Line), Message: fmt.Sprintf("argument %q of %s is not an in: name of its Funcs Usage %v", a.Name, execOwner(e), f.In), Advice: "Use the in: names of the function's Usage"})
		}
	}
	for _, o := range e.Outputs {
		if judge(policy.CheckingYGV034, map[string]any{"output": slices.Contains(f.Out, o.Name)}) {
			out = append(out, finding{At: orLine(o.NameSpan, e.Line), Message: fmt.Sprintf("output %q of %s is not an out: name of its Funcs Usage %v", o.Name, execOwner(e), f.Out), Advice: "Use an out: name of the function's Usage"})
		}
	}
	return out
}
