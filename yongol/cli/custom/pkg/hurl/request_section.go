//ff:func feature=hurl type=parser control=sequence
//ff:what requestSection — 요청 구역 하나
package hurl

// requestSection reads one request section.
func requestSection(r *reader) (Section, *parseError) {
	return parseSection(r, requestSectionKinds, errRequestSectionName)
}
