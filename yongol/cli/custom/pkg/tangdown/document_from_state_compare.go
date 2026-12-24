//ff:func feature=tangdown type=util control=sequence
//ff:what Document.fromStateCompare — 호스트 규칙이 from 상태 꼴(state IsCurrentState·expression Equals, 상태 리터럴과 맥락["<행 키>"]["<열>"])이면 그 열
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// fromStateCompare returns the state column r tests when r is a host rule
// of a from-state form (fromStateForms) whose literal argument is the
// string from and whose context argument is the two-step path
// 맥락["<row key>"]["<column>"] on the subject's row (rowKey).
func (d *Document) fromStateCompare(r *ast.InlineRule, from string) (string, bool) {
	if r.Using == nil {
		return "", false
	}
	p, _ := d.seePath(r.Using.Alias)
	form, ok := fromStateForms[p+"."+r.Using.Name]
	state, okState := ruleArg(r.Args, form.State)
	col, okCol := ruleArg(r.Args, form.Column)
	if !ok || !okState || !okCol || state.Kind != ast.StringArg || state.Value != from {
		return "", false
	}
	if col.Kind != ast.CtxArg || col.Value != rowKey(d.AST.Subject) || col.Sub == "" {
		return "", false
	}
	return col.Sub, true
}
