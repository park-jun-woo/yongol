//ff:func feature=generate type=test control=sequence
//ff:what authFor 시험 — auth 없으면 nil, 있으면 기본값 적용한 방식·비밀 env, claims 정렬·kebab, 역할 클레임, 모든 app의 공개 op
package generate

import (
	"reflect"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestAuthFor(t *testing.T) {
	docs := []*openapi3.T{loadOpenAPI(t, securedOpenAPI)}
	if got := authFor(&manifest.Manifest{}, docs, "m"); got != nil {
		t.Errorf("no auth: got %+v", got)
	}
	m := &manifest.Manifest{Backend: manifest.Backend{Auth: &manifest.Auth{
		Type: "jwt", Mode: "bearer", SecretEnv: "JWT_SECRET", AccessTokenTTL: "15m", RefreshTokenTTL: "168h",
		Claims: map[string]manifest.Claim{"ID": {Key: "id", Type: "int64"}, "UserID": {Key: "user_id", Type: "int64"}},
	}}}
	want := &authData{SessionTTL: "720h", Module: "m", SecretEnv: "JWT_SECRET", AccessTTL: "15m", RefreshTTL: "168h", Mode: "bearer",
		Claims: []claimData{{"id", "id"}, {"user_id", "user-id"}}, PublicOps: []string{"Health", "Login"}}
	if got := authFor(m, docs, "m"); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
	m.Backend.Auth.AccessTokenTTL, m.Backend.Auth.RefreshTokenTTL = "", ""
	if got := authFor(m, docs, "m"); got.AccessTTL != "15m" || got.RefreshTTL != "168h" {
		t.Errorf("default TTL: got %q/%q, want 15m/168h", got.AccessTTL, got.RefreshTTL)
	}

	// Two apps: the public ops of both, sorted; the Role and Roles claims.
	other := loadOpenAPI(t, "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    get:\n      operationId: Archive\n      responses:\n        \"204\": {description: ok}\n")
	m.Backend.Auth.Claims["Role"] = manifest.Claim{Key: "role", Type: "string"}
	m.Backend.Auth.Claims["Roles"] = manifest.Claim{Key: "user_roles", Type: "[]string"}
	got := authFor(m, append(docs, other), "m")
	if !reflect.DeepEqual(got.PublicOps, []string{"Archive", "Health", "Login"}) || !reflect.DeepEqual(got.RoleClaims, []string{"role", "user-roles"}) {
		t.Errorf("two apps: public %v, role claims %v", got.PublicOps, got.RoleClaims)
	}
}
