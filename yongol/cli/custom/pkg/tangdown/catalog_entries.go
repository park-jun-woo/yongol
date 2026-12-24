//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what catalogEntries — features의 op와 구독 handle을 문서 대조용으로 펼친다(feature마다 op 다음 handle)
package tangdown

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/features"
)

// catalogEntries lists the ops, then the topic handles, of every feature
// of f in source order.
func catalogEntries(f *features.Document) []catalogEntry {
	var out []catalogEntry
	for i, ft := range f.Features {
		for j := range ft.Ops {
			out = append(out, catalogEntry{Name: ft.Ops[j].OperationID, What: "op", Feature: ft.ID, Key: fmt.Sprintf("features[%d].ops[%d].op", i, j), Op: &ft.Ops[j]})
		}
		for j := range ft.Topics {
			out = append(out, catalogEntry{Name: ft.Topics[j].Handle, What: "handle", Feature: ft.ID, Key: fmt.Sprintf("features[%d].topics[%d].handle", i, j), Topic: &ft.Topics[j]})
		}
	}
	return out
}
