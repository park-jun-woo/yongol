//ff:func feature=ftoa type=util control=iteration dimension=2
//ff:what unroutedOps — HTTP path가 없는(다른 계약의) features op 이름 집합
package ftoa

import "github.com/park-jun-woo/yongol/pkg/features"

// unroutedOps collects the ops of f without an HTTP path: in a project
// with several contracts they go out by another one only.
func unroutedOps(f *features.Document) map[string]bool {
	out := map[string]bool{}
	for _, ft := range f.Features {
		for _, op := range ft.Ops {
			if _, ok := f.PathAt(op, features.DoorHTTP); !ok {
				out[op.OperationID] = true
			}
		}
	}
	return out
}
