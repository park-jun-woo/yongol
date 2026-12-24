//ff:func feature=postgres type=test-helper control=iteration dimension=1
//ff:what filledDiags — 시험용: 기대 진단 목록마다 filledDiag로 수준·단계를 채운 새 목록(nil은 nil)
package postgres

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// filledDiags applies filledDiag to every expected diagnostic, returning a new
// slice; nil stays nil so "no diagnostics" expectations keep their meaning.
func filledDiags(ds []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	if ds == nil {
		return nil
	}
	out := make([]diagnostic.Diagnostic, len(ds))
	for i, d := range ds {
		out[i] = filledDiag(d)
	}
	return out
}
