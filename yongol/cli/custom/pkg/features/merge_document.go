//ff:func feature=features type=parser control=sequence
//ff:what mergeDocument — 파일 하나의 Document를 합친 Document 뒤에 붙인다(테이블 합치기, feature 이어 붙이기, 위치 옮기기)
package features

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// mergeDocument appends part to doc: its tables (a table doc already has
// is FTP-005, see mergeTables), its features after doc's, and the
// positions of everything it kept, renumbered to doc's feature indices.
// Duplicate feature ids across files are left to Check (FTV-005).
func mergeDocument(doc, part *Document) []diagnostic.Diagnostic {
	dups, diags := mergeTables(doc, part)
	mergePositions(doc.Source.Positions, part.Source.Positions, len(doc.Features), dups)
	doc.Features = append(doc.Features, part.Features...)
	return diags
}
