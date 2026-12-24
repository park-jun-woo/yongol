//ff:func feature=generate type=rule control=iteration dimension=1
//ff:what checkAuthPackages — backend.auth.oidc·api_key가 만드는 패키지와 이름이 같은 사용자 패키지(internal/oidc, internal/apikey)가 있으면 오류(한 폴더에 섞인다)
package generate

import (
	"fmt"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangcore/go/pkg/custom"
)

// checkAuthPackages refuses a user package internal/oidc beside
// backend.auth.oidc and internal/apikey beside backend.auth.api_key or an
// operation that takes API keys as bearer tokens: both
// would be one package of the backend. Without the block the user package
// is copied as any other. refuseMFA does the same for internal/mfa.
func checkAuthPackages(fs *yongol.Fullstack) error {
	if fs.Manifest == nil || fs.Manifest.Manifest == nil {
		return nil
	}
	m := fs.Manifest.Manifest
	for _, g := range []struct {
		block, path string
		on          bool
	}{
		{"backend.auth.oidc", "internal/oidc", hasOIDC(m)},
		{"backend.auth.api_key or a bearer key scheme", "internal/apikey", m.APIKeys() != nil || hasBearerKeys(fs)},
	} {
		if g.on && slices.ContainsFunc(fs.Custom, func(p custom.Package) bool { return p.Path == g.path }) {
			return fmt.Errorf("%s generates the package %s, but the user package %[2]s exists; rename the user package", g.block, g.path)
		}
	}
	return nil
}
