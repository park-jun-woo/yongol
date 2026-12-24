//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what innermost — 오프셋을 포함하는(또는 그 오프셋에서 시작하는) 가장 좁은 요소
package postgres

// innermost returns the narrowest element whose span [start, end) holds
// offset (end is exclusive: a token that starts where an element ends,
// such as the closing ")" of a table, is not inside it), or, when
// mustStart is set, the narrowest element that starts exactly at offset.
func innermost(elems []element, offset int, mustStart bool) (element, bool) {
	best, found := element{}, false
	for _, el := range elems {
		inside := el.start <= offset && offset < el.end && (!mustStart || el.start == offset)
		if inside && (!found || el.end-el.start < best.end-best.start) {
			best, found = el, true
		}
	}
	return best, found
}
