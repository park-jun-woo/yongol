//ff:func feature=stoa type=test-helper control=iteration dimension=1
//ff:what findingLines — 시험용: 발견의 "줄:칸" 목록
package stoa

import "fmt"

// findingLines lists the "line:col" of each finding, for comparing
// detector results.
func findingLines(fs []finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, fmt.Sprintf("%d:%d", f.Pos.Line, f.Pos.Col))
	}
	return out
}
