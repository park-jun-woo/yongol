//ff:func feature=generate type=util control=sequence
//ff:what icoByte — ICO 항목 표의 너비·높이 바이트(256 이상은 0)
package generate

// icoByte is the width or height byte of an ICO directory entry: the
// pixels, or 0 for 256 and more.
func icoByte(n int) byte {
	if n >= 256 {
		return 0
	}
	return byte(n)
}
