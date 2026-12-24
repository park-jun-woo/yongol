//ff:func feature=manifest type=test-helper control=iteration dimension=1
//ff:what diagCodes — Report 진단의 규칙 ID 목록(순서대로)
package manifest

// diagCodes lists the rule IDs of r's diagnostics in order.
func diagCodes(r Report) []string {
	out := make([]string, 0, len(r.Diagnostics))
	for _, d := range r.Diagnostics {
		out = append(out, d.Code)
	}
	return out
}
