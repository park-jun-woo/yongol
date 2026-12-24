//ff:func feature=manifest type=rule control=sequence
//ff:what mo02Exporter — tracing.exporter가 otlp/stdout/noop이 아니다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mo02Exporter finds a tracing.exporter outside otlp, stdout and noop (enabled is not read: X-TRACE-OFF).
func mo02Exporter(in *input) []Finding {
	o := in.m.Backend.Observability
	if o == nil || o.Tracing == nil || !manifestCase(policy.CheckingMFV041, map[string]any{"exporter": o.Tracing.Exporter}) {
		return nil
	}
	return []Finding{{Path: "backend.observability.tracing.exporter", Message: "tracing.exporter " + quote(o.Tracing.Exporter) + " must be otlp, stdout or noop"}}
}
