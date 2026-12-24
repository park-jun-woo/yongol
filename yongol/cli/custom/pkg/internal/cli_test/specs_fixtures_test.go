package cli_test

// A backend-only specs directory that yongl check reads with no
// check-level diagnostic (goodSpecs), as relative path → content.
const (
	goodFeatures = `features:
  - id: health
    name: 상태
    desc: 서버 상태를 본다
    ops:
      - op: Health
        path: GET /health
        desc: 서버 상태를 본다
        public: true
  - id: auth
    name: 인증
    desc: 로그인한다
    ops:
      - op: Login
        path: POST /login
        desc: 로그인한다
        public: true
`
	offFrontendManifest = goodBackend + "frontend:\n  enabled: false\n"
)

// goodSpecs is a backend-only project with every SSOT but STML and Style,
// its one app in the folder shop/.
var goodSpecs = map[string]string{
	"manifest.yaml":                  offFrontendManifest,
	"shop/features.yaml":             goodFeatures,
	"shop/api/openapi.yaml":          goodOpenAPI,
	"dbs/main/users.sql":             goodDDL,
	"dbs/main/models/user/users.sql": goodModels,
	"shop/tests/smoke.hurl":          goodHurl,
	"shop/services/health/Health.md": goodHealth,
	"shop/services/auth/Login.md":    goodLogin,
}
