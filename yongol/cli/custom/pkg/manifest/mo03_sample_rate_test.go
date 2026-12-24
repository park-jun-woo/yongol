//ff:func feature=manifest type=test control=sequence
//ff:what mo03SampleRate — [0,1]은 통과, 밖은 enabled와 무관하게 sample_rate에서 걸린다
package manifest

import "testing"

func TestMo03SampleRate(t *testing.T) {
	expectFindings(t, mo03SampleRate(testInput(t, "kind: Project\n")))
	expectFindings(t, mo03SampleRate(testInput(t, "backend:\n  observability:\n    metrics: {}\n")))
	expectFindings(t, mo03SampleRate(testInput(t, "backend:\n  observability:\n    tracing: {}\n")))
	expectFindings(t, mo03SampleRate(testInput(t, "backend:\n  observability:\n    tracing:\n      sample_rate: 0\n")))
	expectFindings(t, mo03SampleRate(testInput(t, "backend:\n  observability:\n    tracing:\n      sample_rate: 1\n")))
	expectFindings(t, mo03SampleRate(testInput(t, "backend:\n  observability:\n    tracing:\n      sample_rate: 1.5\n")), "backend.observability.tracing.sample_rate")
	expectFindings(t, mo03SampleRate(testInput(t, "backend:\n  observability:\n    tracing:\n      enabled: false\n      sample_rate: -0.1\n")), "backend.observability.tracing.sample_rate")
}
