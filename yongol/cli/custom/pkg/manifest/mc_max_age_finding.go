//ff:func feature=manifest type=helper control=sequence
//ff:what mcMaxAgeFinding — cors max_age가 0 이상 Go duration인지 본다
package manifest

import (
	"time"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mcMaxAgeFinding returns a finding for a non-empty max_age that is not a
// non-negative Go duration. base is the cors block path.
func mcMaxAgeFinding(base string, c *CORS) []Finding {
	if c == nil || c.MaxAge == "" {
		return nil
	}
	if d, err := time.ParseDuration(c.MaxAge); manifestCase(policy.CheckingMFV037, map[string]any{"parsed": err == nil, "nanos": int64(d)}) {
		return nil
	}
	return []Finding{{Path: base + ".max_age", Message: "cors max_age " + quote(c.MaxAge) + " must be a non-negative Go duration such as \"12h\""}}
}
