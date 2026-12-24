//ff:func feature=ftmf type=util control=iteration dimension=3
//ff:what newInput — 모든 app의 features 카탈로그에서 op 이름 집합을 모아 input을 만든다
package ftmf

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// newInput collects the op names of every features op of every app,
// apart those no HTTP request reaches (limited).
func newInput(fts map[string]*features.Document, m *manifest.Document) *input {
	in := &input{Manifest: m, Ops: map[string]bool{}, Unrouted: map[string]bool{}}
	for _, f := range fts {
		if f == nil {
			continue
		}
		for _, ft := range f.Features {
			for _, op := range ft.Ops {
				if !limited(f, op) {
					in.Unrouted[op.OperationID] = true
					continue
				}
				in.Ops[op.OperationID] = true
			}
		}
	}
	return in
}
