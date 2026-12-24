//ff:func feature=manifest type=test control=sequence
//ff:what mo01MetricsPath — /로 시작하거나 빈 경로는 통과, 그 밖은 metrics.path에서 걸린다
package manifest

import "testing"

func TestMo01MetricsPath(t *testing.T) {
	expectFindings(t, mo01MetricsPath(testInput(t, "kind: Project\n")))
	expectFindings(t, mo01MetricsPath(testInput(t, "backend:\n  observability:\n    tracing: {}\n")))
	expectFindings(t, mo01MetricsPath(testInput(t, "backend:\n  observability:\n    metrics:\n      path: /metrics\n")))
	expectFindings(t, mo01MetricsPath(testInput(t, "backend:\n  observability:\n    metrics:\n      path: \"  \"\n")))
	expectFindings(t, mo01MetricsPath(testInput(t, "backend:\n  observability:\n    metrics:\n      path: metrics\n")), "backend.observability.metrics.path")
}
