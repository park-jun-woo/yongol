//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what attachAnnotations — 파일의 주석 토큰마다 표시를 읽어 위치로 대상 요소에 붙인다
package postgres

// attachAnnotations reads every annotation comment of the file and
// attaches it to the element it annotates (see findTarget).
func attachAnnotations(f *sourceFile, frags []fragment) {
	var elems []element
	for _, fr := range frags {
		elems = append(elems, fr.elems...)
	}
	for k, t := range f.tokens {
		if !isComment(t) {
			continue
		}
		if anns := parseAnnotations(f, t); len(anns) > 0 {
			el, found := findTarget(f, elems, k)
			applyAnnotations(f, el, found, anns)
		}
	}
}
