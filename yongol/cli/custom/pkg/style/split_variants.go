//ff:func feature=style type=util control=iteration dimension=1
//ff:what splitVariants — 유틸리티를 대괄호·소괄호 밖의 콜론으로 나눈다(마지막 조각이 바탕)
package style

// splitVariants splits s at colons outside brackets and parentheses, so
// "[&:hover]:x" keeps its arbitrary variant whole. The last part is the
// base; it is never missing.
func splitVariants(s string) []string {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == ':' && depth == 0 {
			parts = append(parts, s[start:i])
			start = i + 1
			continue
		}
		depth = max(depth+charDelta(s[i]), 0)
	}
	return append(parts, s[start:])
}
