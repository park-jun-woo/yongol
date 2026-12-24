//ff:func feature=csst type=util control=sequence
//ff:what classByte — 클래스 이름에 이어질 수 있는 글자([A-Za-z0-9_-])인지
package csst

// classByte reports whether b can continue a class name: a letter, a
// digit, _ or -.
func classByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_' || b == '-'
}
