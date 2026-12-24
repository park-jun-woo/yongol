//ff:func feature=postgres type=parser control=selection
//ff:what applyAnnotation — 검사를 통과한 표시를 대상 요소(열·테이블·INSERT)에 적용한다
package postgres

// applyAnnotation applies a checked annotation to its element.
func applyAnnotation(f *sourceFile, el element, a annotation) {
	switch el.kind {
	case elemColumn:
		col := &el.table.Columns[el.index]
		checkRenameTarget(f, a, col.Name)
		applyColumnAnnotation(col, a)
	case elemTable:
		checkRenameTarget(f, a, el.table.Name)
		applyTableAnnotation(el.table, a)
	case elemInsert:
		el.table.Inserts[el.index].Sentinel = true
	}
}
