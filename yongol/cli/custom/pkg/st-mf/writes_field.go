//ff:func feature=stmf type=util control=iteration dimension=1
//ff:what writesField — app이 ctx["session"][field]를 쓰는 첫 자리(없으면 거짓). 빈 field는 언제나 거짓
package stmf

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// writesField returns the first session write of a to field. An empty
// field (not declared) is never written.
func writesField(a *appSite, field string) (diagnostic.Pos, bool) {
	for _, w := range a.Writes {
		if field != "" && w.Field == field {
			return w.Pos, true
		}
	}
	return diagnostic.Pos{}, false
}
