//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTV-010 — belongs_to 대상 테이블이 tables에 없으면 check
package features

// ft11BelongsToRef finds a belongs_to target missing from tables.
func ft11BelongsToRef(doc *Document) []finding {
	var out []finding
	for _, key := range sortedKeys(doc.Tables) {
		out = append(out, undefinedRefs(doc, key, "tables."+key+".belongs_to", doc.Tables[key].BelongsTo)...)
	}
	return out
}
