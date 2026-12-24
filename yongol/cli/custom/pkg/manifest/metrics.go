//ff:type feature=manifest type=model
//ff:what Metrics — Prometheus 메트릭 설정(기본 켜짐)
package manifest

// Metrics is backend.observability.metrics. Enabled nil means enabled.
type Metrics struct {
	Enabled *bool     `yaml:"enabled"`
	Path    string    `yaml:"path"`
	Buckets []float64 `yaml:"buckets"`
}
