//ff:func feature=tgmf type=util control=iteration dimension=1
//ff:what readsKeys — 문서가 API 키의 값(api-key-id, scopes)을 읽어도 되는지: 업무 문서는 그 업무가, 자원 문서는 app의 어느 op든 키를 받을 때
package tgmf

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// readsKeys reports whether current-claim may hold the values of an API key
// where d runs: a flow document needs an operation of keyOps among its
// endpoints, a resource document serves every flow of the app and needs any.
func readsKeys(d *tangdown.Document, keyOps map[string]bool) bool {
	if d.Kind == tangdown.KindResource {
		return len(keyOps) > 0
	}
	for _, ep := range d.AST.Provides {
		if keyOps[ep.Name] {
			return true
		}
	}
	return false
}
