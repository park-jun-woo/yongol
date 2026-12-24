//ff:func feature=oapg type=test-helper control=iteration dimension=1
//ff:what splitSource — codes.yaml 예시 한 덩어리를 "=== <경로>" 줄에서 파일(경로, 원문)로 나눈다
package oapg

import (
	"strings"
	"testing"
)

// splitSource splits an example of codes.yaml at its "=== <path>" lines
// into [path, source] pairs in order; text before the first line fails.
func splitSource(t *testing.T, src string) [][2]string {
	t.Helper()
	var out [][2]string
	for _, part := range strings.Split("\n"+src, "\n=== ")[1:] {
		path, body, _ := strings.Cut(part, "\n")
		out = append(out, [2]string{path, body})
	}
	if !strings.HasPrefix(src, "=== ") {
		t.Fatalf("example does not start with a \"=== <path>\" line:\n%s", src)
	}
	return out
}
