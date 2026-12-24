//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTV-009 — has_many 대상 테이블이 tables에 없으면 check
package features

// ft10HasManyRef finds a has_many target missing from tables.
func ft10HasManyRef(doc *Document) []finding {
	var out []finding
	for _, key := range sortedKeys(doc.Tables) {
		out = append(out, undefinedRefs(doc, key, "tables."+key+".has_many", doc.Tables[key].HasMany)...)
	}
	return out
}
