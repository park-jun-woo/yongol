//ff:func feature=manifest type=rule control=sequence
//ff:what msh02HSTSShort — hsts.max_age가 1..15551999초(180일 미만)다
package manifest

import (
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// msh02HSTSShort finds an hsts.max_age between 1 and 15551999 seconds (under the 180-day preload minimum).
func msh02HSTSShort(in *input) []Finding {
	sh := in.m.Backend.SecurityHeaders
	if sh == nil || sh.HSTS == nil || !manifestCase(policy.CheckingMFL013, map[string]any{"age": sh.HSTS.MaxAge}) {
		return nil
	}
	return []Finding{{Path: "backend.security_headers.hsts.max_age", Message: "hsts.max_age " + strconv.Itoa(sh.HSTS.MaxAge) + " is under 15552000 seconds (180 days), the preload minimum"}}
}
