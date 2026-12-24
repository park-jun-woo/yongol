//ff:func feature=manifest type=test control=sequence
//ff:what resolveObservability — 메트릭 기본 켜짐·/metrics, 트레이싱 기본 꺼짐
package manifest

import "testing"

func TestResolveObservability(t *testing.T) {
	e := &Effective{Metrics: true, MetricsPath: DefaultMetricsPath}
	resolveObservability(e, nil)
	if !e.Metrics || e.MetricsPath != "/metrics" || e.Tracing {
		t.Errorf("nil block must leave defaults: %+v", e)
	}
	e = &Effective{Metrics: true, MetricsPath: DefaultMetricsPath}
	resolveObservability(e, &Observability{})
	if !e.Metrics || e.Tracing {
		t.Errorf("empty block: metrics on, tracing off: %+v", e)
	}
	e = &Effective{Metrics: true, MetricsPath: DefaultMetricsPath}
	resolveObservability(e, &Observability{Metrics: &Metrics{}, Tracing: &Tracing{}})
	if !e.Metrics || e.MetricsPath != "/metrics" || e.Tracing {
		t.Errorf("empty metrics/tracing blocks: %+v", e)
	}
	e = &Effective{Metrics: true, MetricsPath: DefaultMetricsPath}
	resolveObservability(e, &Observability{Metrics: &Metrics{Enabled: ptrBool(false), Path: "/m"}, Tracing: &Tracing{Enabled: ptrBool(true)}})
	if e.Metrics || e.MetricsPath != "/m" || !e.Tracing {
		t.Errorf("explicit values: %+v", e)
	}
	e = &Effective{Metrics: true, MetricsPath: DefaultMetricsPath}
	resolveObservability(e, &Observability{Tracing: &Tracing{Enabled: ptrBool(false)}})
	if e.Tracing {
		t.Error("tracing enabled false: off")
	}
}
