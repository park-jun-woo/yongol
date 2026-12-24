//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what isReject — 실행 문장이 조건 사안에 걸린 tangstd/errors Response do(거절)인가
package tgmo

import "github.com/tangine/tangcore/go/pkg/ast"

// isReject reports whether e is a rejection: a do of Response on an alias
// of doc whose path is tangstd/errors, conditioned on a case.
func isReject(doc *ast.Document, e ast.Exec) bool {
	if e.Kind != ast.DoExec || e.Func == nil || e.Node == "" || e.Func.Name != "Response" {
		return false
	}
	for _, s := range doc.Sees {
		if s.Alias == e.Func.Alias {
			return s.Package == "tangstd/errors"
		}
	}
	return false
}
