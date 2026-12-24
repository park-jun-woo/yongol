//ff:func feature=features type=util control=iteration dimension=1
//ff:what requiredTables — 테이블마다 name이 비었는지, has_many·belongs_to의 빈 항목, 상태의 빈 이름·빈 다음 상태를 본다
package features

// requiredTables reports every table without a display name, every empty
// item of its has_many and belongs_to, and every empty state name or next
// state, in table key order.
func requiredTables(doc *Document) []finding {
	var out []finding
	for _, key := range sortedKeys(doc.Tables) {
		t, p := doc.Tables[key], "tables."+key
		out = append(out, requiredValues(p, "table "+key, [2]string{"name", t.Name})...)
		out = append(out, emptyItems(p+".has_many", t.HasMany)...)
		out = append(out, emptyItems(p+".belongs_to", t.BelongsTo)...)
		out = append(out, requiredStates(p+".states", t.States)...)
	}
	return out
}
