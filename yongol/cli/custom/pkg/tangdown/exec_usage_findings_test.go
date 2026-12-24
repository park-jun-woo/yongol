//ff:func feature=tangdown type=test control=sequence
//ff:what execUsageFindings — Usage를 모르면 nil, 아니면 in:에 없는 인자 이름(in: 와일드카드 "*"면 없음)과 out:에 없는 출력 이름을 문장 줄에서 찾는다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/custom"
)

func TestExecUsageFindings(t *testing.T) {
	f := custom.Func{Name: "Charge", Kind: custom.KindDo, In: []string{"amount"}, Out: []string{"receipt"}, UsageKnown: true}
	e := ast.Exec{
		Func:    &ast.Ref{Alias: "결제", Name: "Charge"},
		Args:    []ast.DoArg{{Name: "amount", Kind: ast.NumberArg, Value: "1"}, {Name: "bad", Kind: ast.StringArg, Value: "x"}},
		Outputs: []ast.DoOutput{{Key: "pay", Name: "other"}},
		Line:    7,
	}
	if got := execUsageFindings(e, custom.Func{Name: "Charge"}); got != nil {
		t.Errorf("unknown usage: %+v", got)
	}
	got := execUsageFindings(e, f)
	expectLines(t, got, 7, 7)
	ruleMessage(t, got, `argument "bad" of 결제.Charge is not an in: name of its Funcs Usage [amount]`, `output "other" of 결제.Charge is not an out: name of its Funcs Usage [receipt]`)

	e.Args = e.Args[:1]
	e.Outputs[0].Name = "receipt"
	expectLines(t, execUsageFindings(e, f))
	e.Outputs = nil
	expectLines(t, execUsageFindings(e, f))

	// in: wildcard "*" (response.JSON): any argument name, outputs still checked.
	any := custom.Func{Name: "JSON", Kind: custom.KindDo, In: []string{"*"}, UsageKnown: true}
	e.Args = append(e.Args, ast.DoArg{Name: "whatever", Kind: ast.StringArg, Value: "x"})
	expectLines(t, execUsageFindings(e, any))
	e.Outputs = []ast.DoOutput{{Key: "pay", Name: "other"}}
	expectLines(t, execUsageFindings(e, any), 7)
}
