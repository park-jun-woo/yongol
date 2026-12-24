//ff:func feature=cli type=command control=iteration dimension=1
//ff:what printCodes — SSOT의 진단 코드를 한 줄에 하나(코드, 수준, 요약; 은퇴 코드는 표시만)
package cli

import (
	"fmt"
	"io"
)

// printCodes lists the codes of s: code, level and summary; a retired
// code shows only that it is retired.
func printCodes(w io.Writer, s *ssot) {
	for _, c := range codesOf(s) {
		summary := c.Summary
		if c.Retired {
			summary = "(retired)"
		}
		fmt.Fprintf(w, "%-8s %-5s %s\n", c.Code, c.Level, summary)
	}
}
