//ff:func feature=openapi type=test-helper control=iteration dimension=1
//ff:what codeLines — 문서를 파싱해 한 코드의 진단만 "줄:열 코드"로
package openapi

import "fmt"

// codeLines parses src as api.yaml and returns the diagnostics of code as
// "line:col CODE", in order.
func codeLines(src, code string) []string {
	_, ds := Parse("api.yaml", []byte(src))
	out := []string{}
	for _, d := range ds {
		if d.Code == code {
			out = append(out, fmt.Sprintf("%d:%d %s", d.Line, d.Col, d.Code))
		}
	}
	return out
}
