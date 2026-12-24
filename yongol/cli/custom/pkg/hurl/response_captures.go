//ff:func feature=hurl type=util control=iteration dimension=1
//ff:what responseCaptures — 응답의 [Captures] 항목 전부(구역 순서대로)
package hurl

// responseCaptures returns the captures of every [Captures] section of r,
// in source order.
func responseCaptures(r *Response) []Capture {
	var out []Capture
	for _, s := range r.Sections {
		out = append(out, s.Captures...)
	}
	return out
}
