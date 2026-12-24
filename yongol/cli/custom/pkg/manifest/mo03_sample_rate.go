//ff:func feature=manifest type=rule control=sequence
//ff:what mo03SampleRate — tracing.sample_rate가 [0,1] 밖이다
package manifest

import (
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mo03SampleRate finds a tracing.sample_rate outside [0, 1] (enabled is not read: X-TRACE-OFF).
func mo03SampleRate(in *input) []Finding {
	o := in.m.Backend.Observability
	if o == nil || o.Tracing == nil || o.Tracing.SampleRate == nil {
		return nil
	}
	r := *o.Tracing.SampleRate
	if manifestCase(policy.CheckingMFV042, map[string]any{"rate": r}) {
		return nil
	}
	return []Finding{{Path: "backend.observability.tracing.sample_rate", Message: "tracing.sample_rate " + strconv.FormatFloat(r, 'g', -1, 64) + " must be between 0 and 1"}}
}
