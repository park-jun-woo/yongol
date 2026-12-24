//ff:func feature=features type=rule control=iteration dimension=2
//ff:what FTV-016 — has_many·belongs_to, 상태마다 다음 상태 목록과 op 진단 번호에 같은 항목이 두 번 있으면 check
package features

// ft19DuplicateItem finds an item repeated in a table's has_many,
// belongs_to or in the next-state list of one of its states. These lists
// are sets; a repeat is a slip that would also make the hash
// order-sensitive. A state named twice is a duplicate key (FTP-005).
// Ordered diagnostics also require distinct codes within each operation.
func ft19DuplicateItem(doc *Document) []finding {
	var out []finding
	for _, key := range sortedKeys(doc.Tables) {
		t, p := doc.Tables[key], "tables."+key
		out = append(out, duplicateItems(p+".has_many", t.HasMany)...)
		out = append(out, duplicateItems(p+".belongs_to", t.BelongsTo)...)
		out = append(out, duplicateNext(p+".states", t.States)...)
	}
	for _, r := range opRefs(doc) {
		codes := make([]string, len(r.Op.Diagnostics))
		for i, e := range r.Op.Diagnostics {
			codes[i] = e.Code
		}
		out = append(out, duplicateItems(r.Path+".diagnostics", codes)...)
	}
	return out
}
