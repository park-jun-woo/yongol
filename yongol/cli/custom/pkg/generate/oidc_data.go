//ff:type feature=generate type=model
//ff:what oidcData — 생성 패키지 internal/oidc의 값(manifest backend.auth.oidc와 서명 키 변수 이름)
package generate

import "github.com/park-jun-woo/yongol/pkg/manifest"

// oidcData fills templates/oidc.go.tmpl: the block as declared and the
// name of the variable of the token signing secret, from which the key of
// the login cookie is derived.
type oidcData struct {
	manifest.OIDC
	SecretEnv string
}
