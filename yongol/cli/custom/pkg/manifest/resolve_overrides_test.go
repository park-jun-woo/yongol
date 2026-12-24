//ff:func feature=manifest type=test control=sequence
//ff:what Resolve — 선언한 값이 기본값을 덮는다(lang, cors, 프런트, 포트, 메트릭, 트레이싱)
package manifest

import "testing"

func TestResolveOverrides(t *testing.T) {
	m := &Manifest{
		Backend: Backend{
			Lang: "rust", Framework: "axum",
			CORS:          &CORS{Enabled: ptrBool(true)},
			HTTP:          &HTTP{Port: 9000},
			Observability: &Observability{Metrics: &Metrics{Enabled: ptrBool(false), Path: "/m"}, Tracing: &Tracing{Enabled: ptrBool(true)}},
		},
		Frontend: &Frontend{Lang: "ts", Auth: &FrontendAuth{Store: "memory"}},
	}
	e := Resolve(m)
	if e.Lang != "rust" || e.Framework != "axum" || !e.CORS || !e.Frontend || e.FrontendStore != "memory" {
		t.Errorf("stack: %+v", e)
	}
	if e.Metrics || e.MetricsPath != "/m" || !e.Tracing || e.HTTPPort != 9000 {
		t.Errorf("observability/http: %+v", e)
	}
	m.Backend.CORS = &CORS{}
	m.Frontend = &Frontend{Enabled: ptrBool(false), Lang: "ts", Auth: &FrontendAuth{}}
	e = Resolve(m)
	if e.CORS || e.Frontend || e.FrontendStore != "localStorage" {
		t.Errorf("cors without enabled is off; frontend enabled false is off; empty store is localStorage: %+v", e)
	}
}
