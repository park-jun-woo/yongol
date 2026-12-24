//ff:func feature=manifest type=util control=sequence
//ff:what resolveObservability — 메트릭(기본 켜짐, /metrics)과 트레이싱(기본 꺼짐)
package manifest

// resolveObservability fills the metrics and tracing switches.
func resolveObservability(e *Effective, o *Observability) {
	if o == nil {
		return
	}
	if o.Metrics != nil {
		e.Metrics = boolOr(o.Metrics.Enabled, true)
		e.MetricsPath = stringOr(o.Metrics.Path, DefaultMetricsPath)
	}
	e.Tracing = o.Tracing != nil && boolOr(o.Tracing.Enabled, false)
}
