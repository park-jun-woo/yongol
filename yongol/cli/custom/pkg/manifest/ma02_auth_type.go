//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what ma02AuthType — auth.type이 jwt도 tongmun도 아니거나, tongmun인데 받지 않는 계약이나 JWT 전용 옵션을 적었다
package manifest

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// ma02AuthType finds an auth.type other than jwt and tongmun. With tongmun
// it finds contracts other than openapi alone, with opencli or with both opencli and asyncapi, and every
// written option that belongs to tokens (tongmunOptions).
func ma02AuthType(in *input) []Finding {
	a := in.m.Backend.Auth
	if a == nil {
		return nil
	}
	if manifestCase(policy.CheckingMFV007, map[string]any{"authType": a.Type}) {
		return []Finding{{Path: "backend.auth.type", Message: "auth.type " + quote(a.Type) + " is neither \"jwt\" nor \"tongmun\""}}
	}
	if a.Type != authTongmun {
		return nil
	}
	var out []Finding
	if manifestCase(policy.CheckingTongmunContracts, map[string]any{"contracts": strings.Join(in.e.Controllers, "+")}) {
		out = append(out, Finding{Path: "backend.auth.type", Message: "auth.type \"tongmun\" needs backend.controller openapi, [openapi, opencli] or [openapi, opencli, asyncapi], not " + strings.Join(in.e.Controllers, ", ")})
	}
	for _, option := range tongmunOptions(in) {
		if manifestCase(policy.CheckingTongmunOption, map[string]any{"option": option}) {
			out = append(out, Finding{Path: option, Message: option + " is an option of jwt; auth.type \"tongmun\" does not take it"})
		}
	}
	return out
}
