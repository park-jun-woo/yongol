//ff:func feature=postgres type=test-helper control=iteration dimension=1
//ff:what allElems — 시험용: 조각들의 요소를 한 목록으로 모은다(attachAnnotations와 같은 순서)
package postgres

// allElems concatenates the elements of frags in order.
func allElems(frags []fragment) []element {
	var elems []element
	for _, fr := range frags {
		elems = append(elems, fr.elems...)
	}
	return elems
}
