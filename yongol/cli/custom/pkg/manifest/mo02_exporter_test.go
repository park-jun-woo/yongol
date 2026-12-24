//ff:func feature=manifest type=test control=sequence
//ff:what mo02Exporter — otlp/stdout/noop과 빈 값은 통과, 다른 값은 enabled와 무관하게 걸린다
package manifest

import "testing"

func TestMo02Exporter(t *testing.T) {
	expectFindings(t, mo02Exporter(testInput(t, "kind: Project\n")))
	expectFindings(t, mo02Exporter(testInput(t, "backend:\n  observability:\n    metrics: {}\n")))
	expectFindings(t, mo02Exporter(testInput(t, "backend:\n  observability:\n    tracing:\n      exporter: noop\n")))
	expectFindings(t, mo02Exporter(testInput(t, "backend:\n  observability:\n    tracing:\n      enabled: true\n      exporter: jaeger\n")), "backend.observability.tracing.exporter")
	expectFindings(t, mo02Exporter(testInput(t, "backend:\n  observability:\n    tracing:\n      enabled: false\n      exporter: jaeger\n")), "backend.observability.tracing.exporter")
}
