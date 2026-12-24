//ff:func feature=manifest type=rule control=sequence
//ff:what mt02AccessTTLLong — access 토큰 수명이 30분을 넘으면 발견
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mt02AccessTTLLong reports an access token lifetime over 30 minutes
// (OWASP guidance, MFL-005). Unparsable values are MFV-021's concern.
func mt02AccessTTLLong(in *input) []Finding {
	d, path, ok := mtTokenDuration(in, TokenAccess)
	if !manifestCase(policy.CheckingMFL005, map[string]any{"seconds": d.Seconds(), "parsed": ok}) {
		return nil
	}
	return []Finding{{Path: path, Message: "access token ttl " + d.String() + " exceeds the recommended maximum of 30m"}}
}
