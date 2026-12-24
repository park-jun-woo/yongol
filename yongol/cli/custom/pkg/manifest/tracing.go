//ff:type feature=manifest type=model
//ff:what Tracing — OpenTelemetry 트레이싱 설정(기본 꺼짐)
package manifest

// Tracing is backend.observability.tracing. It is opt-in: Enabled must be true.
type Tracing struct {
	Enabled      *bool    `yaml:"enabled"`
	ServiceName  string   `yaml:"service_name"`
	Exporter     string   `yaml:"exporter"` // otlp | stdout | noop
	OtlpEndpoint string   `yaml:"otlp_endpoint"`
	SampleRate   *float64 `yaml:"sample_rate"` // [0, 1]; nil = 1.0
	WrapCalls    *bool    `yaml:"wrap_calls"`
}
