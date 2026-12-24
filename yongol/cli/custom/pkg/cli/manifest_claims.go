//ff:func feature=cli type=util control=sequence
//ff:what manifestClaims — manifest backend.auth.claims(읽지 못했거나 auth가 없으면 nil)
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// manifestClaims returns the backend.auth.claims of the parsed manifest
// of fs, nil when there is no manifest or no backend.auth.
func manifestClaims(fs *yongol.Fullstack) map[string]manifest.Claim {
	if fs.Manifest == nil || fs.Manifest.Manifest == nil || fs.Manifest.Manifest.Backend.Auth == nil {
		return nil
	}
	return fs.Manifest.Manifest.Backend.Auth.Claims
}
