//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what ignoreRepeatedSections — 같은 종류의 둘째 구역부터는 Hurl이 쓰지 않으므로 HUP-003
package hurl

// ignoreRepeatedSections reports every section whose kind already appeared
// in the same request or response. The grammar allows them ([Asserts]
// twice, or [Query] beside [QueryStringParams]) but Hurl 6.0.0 only uses
// the first section of each kind and ignores the others.
func ignoreRepeatedSections(r *reader, sections []Section) {
	first := map[SectionKind]string{}
	for _, s := range sections {
		if name, seen := first[s.Kind]; seen {
			r.ignore(s.Pos, "Hurl 6.0.0 uses only the first ["+name+"] section and ignores this ["+s.Name+"] section")
			continue
		}
		first[s.Kind] = s.Name
	}
}
