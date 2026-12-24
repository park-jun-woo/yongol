//ff:func feature=style type=util control=sequence
//ff:what isColor — 소문자 값이 색인가(hex, CSS 색 함수, transparent, currentcolor; 색 이름은 아님)
package style

// isColor reports whether the lowercase value v is a color the subset
// accepts: hex, a CSS color function, transparent or currentcolor. Named
// colors (red, white) are not accepted: a token states the exact value.
func isColor(v string) bool {
	return hexColor.MatchString(v) || funcColor.MatchString(v) || v == "transparent" || v == "currentcolor"
}
