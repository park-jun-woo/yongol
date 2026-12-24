//ff:type feature=manifest type=model
//ff:what Observability — 메트릭과 트레이싱
package manifest

// Observability is backend.observability.
type Observability struct {
	Metrics *Metrics `yaml:"metrics"`
	Tracing *Tracing `yaml:"tracing"`
}
