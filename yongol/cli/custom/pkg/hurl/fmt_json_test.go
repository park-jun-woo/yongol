//ff:func feature=hurl type=test-helper control=sequence
//ff:what fmtJSON — 값을 JSON 문자열로(시험 비교용)
package hurl

import "encoding/json"

// fmtJSON renders v as compact JSON for one-string comparisons in tests.
func fmtJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
