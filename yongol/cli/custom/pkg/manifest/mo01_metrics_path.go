//ff:func feature=manifest type=rule control=sequence
//ff:what mo01MetricsPath — metrics.path가 /로 시작하지 않는다
package manifest

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mo01MetricsPath finds a non-blank metrics.path that does not start with "/".
func mo01MetricsPath(in *input) []Finding {
	o := in.m.Backend.Observability
	if o == nil || o.Metrics == nil {
		return nil
	}
	p := strings.TrimSpace(o.Metrics.Path)
	if !manifestCase(policy.CheckingMFV040, map[string]any{"path": p}) {
		return nil
	}
	return []Finding{{Path: "backend.observability.metrics.path", Message: "metrics.path " + quote(p) + " must start with \"/\""}}
}
