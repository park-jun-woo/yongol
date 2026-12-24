//ff:func feature=openapi type=test-helper control=iteration dimension=1
//ff:what diagLines — 진단을 "줄:열 코드" 문자열 목록으로(위치 비교용)
package openapi

import (
	"fmt"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// diagLines renders diagnostics as "line:col CODE" for compact comparison.
func diagLines(ds []diagnostic.Diagnostic) []string {
	out := []string{}
	for _, d := range ds {
		out = append(out, fmt.Sprintf("%d:%d %s", d.Line, d.Col, d.Code))
	}
	return out
}
