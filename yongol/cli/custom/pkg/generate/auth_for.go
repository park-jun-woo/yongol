//ff:func feature=generate type=util control=iteration dimension=1
//ff:what authFor — manifest backend.auth에서 JWT 인증 값(없거나 type이 tongmun이면 nil): 비밀 env, TTL, 방식, claims(kebab), 역할 클레임, 모든 app의 공개 op
package generate

import (
	"sort"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// authFor returns the auth values of the generated backend, nil without
// backend.auth and with type tongmun (tongmunFor). The claims are sorted by JWT key; the role claims are the
// kebab keys of the Role and Roles claims (the ones declared); the mode
// and secret env are the resolved ones (defaults applied); an empty TTL
// takes the GRAMMAR default (15m access, 168h refresh). The public
// operations are those of every app's OpenAPI document docs, together
// (operationIds are unique across apps). MFA is set when two-factor login
// is on (mfaFor).
func authFor(m *manifest.Manifest, docs []*openapi3.T, module string) *authData {
	a := m.Backend.Auth
	if a == nil || isTongmun(m) {
		return nil
	}
	e := manifest.Resolve(m)
	access, refresh := a.AccessTokenTTL, a.RefreshTokenTTL
	if access == "" {
		access = manifest.DefaultAccessTokenTTL
	}
	if refresh == "" {
		refresh = manifest.DefaultRefreshTokenTTL
	}
	d := &authData{Module: module, SecretEnv: e.SecretEnv, AccessTTL: access, RefreshTTL: refresh, Mode: e.AuthMode}
	d.SessionTTL = manifest.DefaultSessionTTL
	if a.SessionTTL != "" {
		d.SessionTTL = a.SessionTTL
	}
	d.SessionChecks = a.SessionChecks
	d.RevokeAll = a.DetectReuseLogoutAll != nil && *a.DetectReuseLogoutAll
	d.OIDC = a.OIDC != nil
	for _, doc := range docs {
		d.PublicOps = append(d.PublicOps, publicOps(doc)...)
	}
	sort.Strings(d.PublicOps)
	for field, c := range a.Claims {
		d.Claims = append(d.Claims, claimData{Key: c.Key, Kebab: kebabName(c.Key)})
		if field == "Role" || field == "Roles" {
			d.RoleClaims = append(d.RoleClaims, kebabName(c.Key))
		}
	}
	sort.Slice(d.Claims, func(i, j int) bool { return d.Claims[i].Key < d.Claims[j].Key })
	sort.Strings(d.RoleClaims)
	d.MFA = mfaFor(e, a, docs, module, d.Claims)
	return d
}
