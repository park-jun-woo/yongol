//ff:func feature=generate type=util control=iteration dimension=1
//ff:what rateLimitsFor — manifest backend.rate_limit을 op 이름 순 rateData로(기간은 time.Duration 식)
package generate

import (
	"fmt"
	"sort"
	"time"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// rateLimitsFor turns backend.rate_limit into rateData sorted by
// operationId. An unparsable period is an error (yongl manifest check
// reports it first).
func rateLimitsFor(limits map[string]*manifest.RateLimit) ([]rateData, error) {
	var out []rateData
	for op, l := range limits {
		d, err := time.ParseDuration(l.Period)
		if err != nil {
			return nil, fmt.Errorf("backend.rate_limit.%s.period: %w", op, err)
		}
		out = append(out, rateData{Op: op, Rate: l.Rate, Period: fmt.Sprintf("time.Duration(%d)", int64(d))})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Op < out[j].Op })
	return out, nil
}
