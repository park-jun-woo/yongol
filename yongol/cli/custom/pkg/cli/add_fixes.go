//ff:func feature=cli type=util control=iteration dimension=1
//ff:what addFixes — SSOT 하나의 코드마다 codes.yaml fix를 맵에 넣는다(빈 fix는 넣지 않는다)
package cli

// addFixes records the fix of every code of s that has one.
func addFixes(out map[string]string, s *ssot) {
	for _, c := range codesOf(s) {
		if c.Fix != "" {
			out[c.Code] = c.Fix
		}
	}
}
