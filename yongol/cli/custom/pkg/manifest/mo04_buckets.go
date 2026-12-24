//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mo04Buckets — metrics.buckets가 양수 증가열이 아니다
package manifest

import (
	"cmp"
	"math"
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mo04Buckets finds buckets that are not positive or not strictly above the previous one.
func mo04Buckets(in *input) []Finding {
	o := in.m.Backend.Observability
	if o == nil || o.Metrics == nil {
		return nil
	}
	var out []Finding
	for i, b := range o.Metrics.Buckets {
		previous := 0.0
		if i > 0 {
			previous = o.Metrics.Buckets[i-1]
		}
		if manifestCase(policy.CheckingMFV043, map[string]any{"sign": cmp.Compare(b, 0), "change": cmp.Compare(b, previous), "notANumber": math.IsNaN(previous)}) {
			continue
		}
		out = append(out, Finding{Path: "backend.observability.metrics.buckets[" + strconv.Itoa(i) + "]", Message: "metrics.buckets[" + strconv.Itoa(i) + "] " + strconv.FormatFloat(b, 'g', -1, 64) + " must be positive and greater than the previous bucket"})
	}
	return out
}
