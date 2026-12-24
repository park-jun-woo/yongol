//ff:func feature=manifest type=rule control=sequence
//ff:what mt03RefreshNotLonger — refresh 수명이 access 수명 이하면 발견
package manifest

import (
	"cmp"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mt03RefreshNotLonger reports a refresh token that does not outlive the
// access token (MFL-006). Both lifetimes must parse.
func mt03RefreshNotLonger(in *input) []Finding {
	access, _, okA := mtTokenDuration(in, TokenAccess)
	refresh, path, okR := mtTokenDuration(in, TokenRefresh)
	if !manifestCase(policy.CheckingMFL006, map[string]any{"deltaSign": cmp.Compare(refresh, access), "accessParsed": okA, "refreshParsed": okR}) {
		return nil
	}
	return []Finding{{Path: path, Message: "refresh token ttl " + refresh.String() + " must be longer than access token ttl " + access.String()}}
}
