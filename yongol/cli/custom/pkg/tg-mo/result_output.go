//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what resultOutput — do가 출력 result를 쓰는 맥락 출력(없으면 거짓)
package tgmo

import "github.com/tangine/tangcore/go/pkg/ast"

// resultOutput returns the output of e that takes the do's output result
// (해서 {result: 맥락["<key>"]} 에 쓴다), the only output a model do sets.
func resultOutput(e ast.Exec) (ast.DoOutput, bool) {
	for _, o := range e.Outputs {
		if o.Name == "result" {
			return o, true
		}
	}
	return ast.DoOutput{}, false
}
