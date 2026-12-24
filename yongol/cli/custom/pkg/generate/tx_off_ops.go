//ff:func feature=generate type=util control=iteration dimension=2
//ff:what txOffOps — features op·구독 handle 중 transaction: false인 것(쓰기가 있어도 트랜잭션을 열지 않는다)
package generate

import "github.com/park-jun-woo/yongol/pkg/features"

// txOffOps returns the operationIds and topic handles whose features
// entry says `transaction: false`: their flows run without a transaction even when
// they write (each model do commits on its own). A nil catalog has none.
func txOffOps(f *features.Document) map[string]bool {
	out := map[string]bool{}
	if f == nil {
		return out
	}
	for _, ft := range f.Features {
		for _, op := range ft.Ops {
			if op.Transaction != nil && !*op.Transaction {
				out[op.OperationID] = true
			}
		}
		for _, t := range ft.Topics {
			if t.Transaction != nil && !*t.Transaction {
				out[t.Handle] = true
			}
		}
	}
	return out
}
