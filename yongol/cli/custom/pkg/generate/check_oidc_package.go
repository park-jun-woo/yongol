//ff:func feature=generate type=rule control=sequence
//ff:what checkOIDCPackage — backend.auth.oidc가 있는데 사용자 패키지 internal/oidc도 있으면 오류(생성 패키지와 한 폴더에 섞인다)
package generate

import (
	"errors"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangcore/go/pkg/custom"
)

// checkOIDCPackage refuses a user package internal/oidc beside
// backend.auth.oidc: both would be the package internal/oidc of the
// backend. Without the block the user package is copied as any other.
func checkOIDCPackage(fs *yongol.Fullstack) error {
	if fs.Manifest == nil || fs.Manifest.Manifest == nil || !hasOIDC(fs.Manifest.Manifest) {
		return nil
	}
	if !slices.ContainsFunc(fs.Custom, func(p custom.Package) bool { return p.Path == "internal/oidc" }) {
		return nil
	}
	return errors.New("backend.auth.oidc generates the package internal/oidc, but the user package internal/oidc exists; rename the user package")
}
