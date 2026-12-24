//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what sameShape — 두 마디 목록이 매개변수 이름만 빼고 같은가
package openapi

// sameShape reports whether two segment lists of one length are the same
// once every whole-segment {param} is taken as one placeholder.
func sameShape(as, bs []string) bool {
	for i := range as {
		an, aParam := wholeParam(as[i])
		bn, bParam := wholeParam(bs[i])
		if aParam != bParam || (!aParam && an != bn) {
			return false
		}
	}
	return true
}
