//ff:func feature=generate type=test-helper control=sequence
//ff:what backendFullstack — 시험용 Fullstack(sqlc specs, app 두 개: shop은 OpenAPI·TANGDOWN services, back-office는 접두사·도메인·역할을 가진 OpenAPI, 인증·요청 제한 manifest)과 arts 폴더
package generate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

const backendOpenAPI = `openapi: 3.1.0
info: {title: t, version: "1"}
security: [{bearerAuth: []}]
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer}
  schemas:
    ErrorResponse:
      type: object
      required: [code, error]
      properties:
        code: {type: string}
        error: {type: string}
    User:
      type: object
      required: [id, email]
      properties:
        id: {type: integer, format: int64}
        email: {type: string}
paths:
  /me:
    get:
      operationId: GetMe
      responses:
        "200": {description: ok, content: {application/json: {schema: {$ref: "#/components/schemas/User"}}}}
        "401": {description: no, content: {application/json: {schema: {$ref: "#/components/schemas/ErrorResponse"}}}}
  /login:
    post:
      operationId: Login
      security: []
      responses:
        "204": {description: ok}
`

// officeOpenAPI is the back-office app: one signed-in op, one guest op.
const officeOpenAPI = `openapi: 3.1.0
info: {title: t, version: "1"}
security: [{bearerAuth: []}]
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer}
paths:
  /users:
    get:
      operationId: ListUsers
      responses:
        "204": {description: ok}
  /status:
    get:
      operationId: OfficeStatus
      security: []
      responses:
        "204": {description: ok}
`

// backendFullstack writes a specs folder (sqlc into <dir>/arts/backend; the
// apps shop, with OpenAPI and services, and back-office, with OpenAPI only)
// and returns its Fullstack and <dir>/arts/backend. back-office has the
// route prefix /admin, the domain admin.example.com and the role admin.
func backendFullstack(t *testing.T) (*yongol.Fullstack, string) {
	t.Helper()
	dir := sqlcSpecs(t, map[string]string{
		"specs/shop/api/openapi.yaml":          backendOpenAPI,
		"specs/shop/services/users.md":         usersDoc,
		"specs/shop/services/account/GetMe.md": getMeDoc,
		"specs/back-office/api/openapi.yaml":   officeOpenAPI,
	})
	specs := filepath.Join(dir, "specs")
	set, diags := tangdown.ParseDir(filepath.Join(specs, "shop"), "ko")
	if len(diags) > 0 {
		t.Fatal(diags)
	}
	doc := func(app string) *openapi.Document {
		file := filepath.Join(specs, app, "api", "openapi.yaml")
		src, _ := os.ReadFile(file)
		return &openapi.Document{File: file, T: loadOpenAPI(t, string(src))}
	}
	on := true
	m := &manifest.Manifest{
		Backend: manifest.Backend{
			Module: "example.com/be",
			Auth: &manifest.Auth{Type: "jwt", Mode: "bearer", SecretEnv: "JWT_SECRET", AccessTokenTTL: "15m",
				Claims: map[string]manifest.Claim{"ID": {Key: "id"}, "Role": {Key: "role"}}},
			RateLimit: map[string]*manifest.RateLimit{"Login": {Rate: 5, Period: "1m"}},
			CORS:      &manifest.CORS{Enabled: &on, AllowOrigins: []string{"https://a"}},
		},
		Apps: map[string]*manifest.App{"back-office": {RoutePrefix: "/admin", Domains: []string{"admin.example.com"}, Roles: []string{"admin"}}},
	}
	return &yongol.Fullstack{
		SpecsDir: specs,
		Manifest: &manifest.Document{Manifest: m},
		Apps: map[string]*yongol.App{
			"shop":        {OpenAPI: doc("shop"), Services: set},
			"back-office": {OpenAPI: doc("back-office")},
		},
		Databases: map[string]*yongol.Database{"main": {Name: "main"}},
	}, filepath.Join(dir, "arts", "backend")
}
