//ff:func feature=style type=util control=selection
//ff:what toPx — px·rem 길이를 px로(rem = 16px), 그 밖의 단위는 비교할 수 없다
package style

// toPx converts a px or rem length (or 0) to pixels, taking 1rem as 16px.
// Other units depend on context and are not comparable.
func toPx(v string) (float64, bool) {
	n, unit, ok := lengthUnit(v)
	switch {
	case !ok:
		return 0, false
	case unit == "px" || unit == "":
		return n, true
	case unit == "rem":
		return n * 16, true
	default:
		return 0, false
	}
}
