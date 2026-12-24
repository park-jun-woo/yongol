//ff:func feature=hurl type=parser control=sequence
//ff:what responseSection — 응답 구역 하나
package hurl

// responseSection reads one response section.
func responseSection(r *reader) (Section, *parseError) {
	return parseSection(r, responseSectionKinds, errResponseSectionName)
}
