//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Document.deepRuleReferences — 규칙들의 인자(객체·배열 안쪽까지)와 근거가 읽는 맥락 경로를 업무 op의 것으로
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// deepRuleReferences is ruleReferences of every rule with the reads inside
// object and array arguments (flatArgs), owned by the operation op.
func (d *Document) deepRuleReferences(op string, rules []ast.InlineRule) []Reference {
	var out []Reference
	for _, r := range rules {
		r.Args = flatArgs(r.Args)
		out = append(out, d.ruleReferences(r)...)
	}
	for i := range out {
		out[i].Doc = op
	}
	return out
}
