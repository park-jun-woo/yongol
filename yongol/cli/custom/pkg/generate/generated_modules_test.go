//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestGeneratedModules — 계약·DB·인증·요청 제한 조합마다 생성 go.mod가 직접 의존성을 판까지 다 적어서, go mod tidy가 새 모듈을 찾거나 판을 바꾸지 않는다
package generate

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestGeneratedModules(t *testing.T) {
	if testing.Short() {
		t.Skip("generated backends")
	}
	for _, bin := range []string{"oapi-codegen", "sqlc"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin)
		}
	}
	const auth = "  auth: {type: jwt, user_table: users, claims: {ID: \"id:int64\", Role: \"role:string\"}}\n  rate_limit: {Login: {rate: 100, period: 1m}}\n"
	const cors = "  cors: {enabled: true, allow_origins: [\"https://a.example\"]}\n"
	const ws = "  ws: {port: 8443, tls: {cert_env: CERT, key_env: KEY, client_ca_env: CA}}\n"
	sockets := func(backend string, apps ...string) func(*testing.T) (*yongol.Fullstack, string) {
		return func(t *testing.T) (*yongol.Fullstack, string) {
			fs, arts := socketSpecs(t, backend, apps...)
			return fs, filepath.Join(arts, "backend")
		}
	}
	for name, project := range map[string]func(*testing.T) (*yongol.Fullstack, string){
		"openapi, db":                 backendFullstack,
		"openapi, opencli, db, queue": mixedFullstack,
		"mfa, db":                     func(t *testing.T) (*yongol.Fullstack, string) { return mfaFullstack(t, nil) },
		"api key, db": func(t *testing.T) (*yongol.Fullstack, string) {
			fs, dir := backendFullstack(t)
			a := fs.Manifest.Manifest.Backend.Auth
			a.UserTable, a.APIKey = "users", &manifest.APIKey{Prefix: "shop_", Table: "api_keys"}
			return fs, dir
		},
		"oidc": func(t *testing.T) (*yongol.Fullstack, string) {
			fs, arts := oidcSpecs(t, "https://idp.example", true, "", nil)
			return fs, filepath.Join(arts, "backend")
		},
		"openapi":                    sockets(auth, "web"),
		"openapi, asyncapi":          sockets("  controller: [openapi, asyncapi]\n"+auth+cors+ws, "web", "relay"),
		"openapi, opencli, asyncapi": sockets("  controller: [openapi, opencli, asyncapi]\n"+auth+cors+ws, "web", "relay", "tool"),
		"opencli, asyncapi":          sockets("  controller: [opencli, asyncapi]\n"+ws, "tool", "agents"),
		"asyncapi":                   sockets("  controller: asyncapi\n"+ws, "agents"),
		"opencli":                    sockets("  controller: opencli\n", "plain"),
	} {
		t.Run(name, func(t *testing.T) {
			fs, dir := project(t)
			if err := generateBackend(fs, dir); err != nil {
				t.Fatal(err)
			}
			tidyKeepsModules(t, dir)
		})
	}
}
