//ff:func feature=manifest type=util control=sequence
//ff:what icoSide — ICO 항목의 너비·높이 바이트를 픽셀 수로(0은 256)
package manifest

// icoSide turns an ICO directory entry's width or height byte into
// pixels: 0 means 256.
func icoSide(b byte) int {
	if b == 0 {
		return 256
	}
	return int(b)
}
