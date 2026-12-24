//ff:func feature=style type=util control=iteration dimension=1
//ff:what expandHex — 짧은 hex(3·4자리)를 긴 꼴(6·8자리)로, 긴 꼴은 그대로
package style

// expandHex doubles every digit of a 3- or 4-digit hex; 6 and 8 digits
// are returned as they are.
func expandHex(h string) string {
	if len(h) > 4 {
		return h
	}
	out := make([]byte, 0, 2*len(h))
	for i := 0; i < len(h); i++ {
		out = append(out, h[i], h[i])
	}
	return string(out)
}
