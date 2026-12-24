//ff:func feature=postgres type=test-helper control=iteration dimension=1
//ff:what diagLines — 시험용: 쌓인 진단을 "줄:열 코드 메시지" 문자열 목록으로 바꾼다
package postgres

import (
	"fmt"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// diagLines renders diagnostics as "line:col CODE message" for comparison.
func diagLines(diags []diagnostic.Diagnostic) []string {
	out := []string{}
	for _, d := range diags {
		out = append(out, fmt.Sprintf("%d:%d %s %s", d.Line, d.Col, d.Code, d.Message))
	}
	return out
}
