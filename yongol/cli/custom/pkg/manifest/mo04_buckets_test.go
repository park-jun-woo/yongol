//ff:func feature=manifest type=test control=sequence
//ff:what mo04Buckets — 양수 증가열은 통과, 0 이하·비증가는 buckets[i]에서 걸린다
package manifest

import "testing"

func TestMo04Buckets(t *testing.T) {
	expectFindings(t, mo04Buckets(testInput(t, "kind: Project\n")))
	expectFindings(t, mo04Buckets(testInput(t, "backend:\n  observability:\n    tracing: {}\n")))
	expectFindings(t, mo04Buckets(testInput(t, "backend:\n  observability:\n    metrics:\n      buckets: [0.1, 0.5, 1]\n")))
	bad := "backend:\n  observability:\n    metrics:\n      buckets: [0, 0.5, 0.5, 0.2, 1]\n"
	p := "backend.observability.metrics.buckets["
	expectFindings(t, mo04Buckets(testInput(t, bad)), p+"0]", p+"2]", p+"3]")
}
