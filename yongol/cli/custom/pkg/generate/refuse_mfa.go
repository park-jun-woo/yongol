//ff:func feature=generate type=util control=iteration dimension=1
//ff:what refuseMFA — 2단계 인증을 켰는데 OpenAPI 계약이 없거나 로그인에 꼭 필요한 yongol/mfa의 do를 아무 업무도 부르지 않으면 생성을 거부한다
package generate

import (
	"fmt"
	"slices"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangcore/go/pkg/custom"
)

// refuseMFA is the error of a project that turns two-factor login on
// without what makes it work: an OpenAPI contract, whose requests carry the
// restricted tokens, and operations that call every step of the flow
// (tangdown.MissingMFACalls, also TGMFV-005). A backend that only looks
// protected is not generated. A user package internal/mfa would be mixed
// into the generated one and is refused too.
func refuseMFA(fs *yongol.Fullstack, eff *manifest.Effective) error {
	if !eff.MFA {
		return nil
	}
	if !eff.Has(manifest.ControllerOpenAPI) {
		return fmt.Errorf("backend.auth.mfa: two-factor login needs an openapi contract in backend.controller; refusing to generate")
	}
	if slices.ContainsFunc(fs.Custom, func(p custom.Package) bool { return p.Path == "internal/mfa" }) {
		return fmt.Errorf("backend.auth.mfa generates the package internal/mfa, but the user package internal/mfa exists; rename the user package")
	}
	var sets []*tangdown.Set
	for _, app := range fs.Apps {
		sets = append(sets, app.Services)
	}
	if missing := tangdown.MissingMFACalls(sets); len(missing) > 0 {
		return fmt.Errorf("backend.auth.mfa: no operation calls %s.%s; refusing to generate an unfinished two-factor login", tangdown.PathMFA, strings.Join(missing, ", "+tangdown.PathMFA+"."))
	}
	return nil
}
