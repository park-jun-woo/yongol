package cli

// Test inputs that the SSOT packages accept with no check diagnostic, and
// paths of the packages' own testdata.
const (
	goodBackend = `apiVersion: yongol/v1
kind: Project
metadata:
  name: shop
  version: "0.1.0"
roles: []
backend:
  module: github.com/acme/shop
  tangdown: ko
  auth:
    type: jwt
    secret_env: JWT_SECRET
    user_table: users
    claims:
      ID: id:int64
      Role: role:string
  rate_limit:
    Login:
      rate: 5
      period: 1m
  http:
    trusted_proxies: ["10.0.0.0/8"]
`
	goodManifest = goodBackend + `frontend:
  enabled: true
  lang: typescript
  framework: react
  bundler: vite
`
	// offManifest turns the frontend off (frontend.enabled: false, a
	// backend-only project) but keeps frontend keys that would be wrong (a
	// bundler name that is not vite): they are ignored, not checked.
	offManifest = goodBackend + `frontend:
  enabled: false
  lang: typescript
  framework: react
  bundler: webpack
`
	// appsManifest is goodManifest with two app blocks (folders admin/
	// and shop/).
	appsManifest = goodManifest + `admin:
  route_prefix: /admin
shop:
  route_prefix: /shop
`
	goodOpenAPI = `openapi: 3.1.0
info:
  title: shop
  version: 1.0.0
paths:
  /health:
    get:
      operationId: Health
      responses:
        "200":
          description: ok
        "503":
          description: unavailable
          content:
            application/json:
              schema:
                type: object
                required: [code, error]
                properties:
                  code: {type: string}
                  error: {type: string}
  /login:
    post:
      operationId: Login
      responses:
        "200":
          description: ok
        "503":
          description: unavailable
          content:
            application/json:
              schema:
                type: object
                required: [code, error]
                properties:
                  code: {type: string}
                  error: {type: string}
`
	goodHurl   = "GET {{host}}/health\nHTTP 200\n\nPOST {{host}}/login\nHTTP 200\n"
	goodHealth = "# 상태\n\n## tangdown:주제\n- 이 문서는 `health` 의 `Health` 이다\n\n## tangdown:참조\n- `error` 는 `tangstd/errors` 에서 참조한다\n- `expression` 은 `tangstd/expression` 에서 참조한다\n\n## tangdown:규칙\n- `요청 있음` 은 {value: 맥락[\"client\"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다\n\n## tangdown:사안\n- `살아 있음` 의 경우에\n  1. `요청 있음` 은 일반 규칙이다\n\n## tangdown:업무\n- `Health` 를 한다면\n  1. `살아 있음` 이 아니면 {code: 503, message: \"Unavailable\"} 로 `error`.`Response` 한다\n"
	// goodLogin is goodHealth as the op Login of the folder auth: with auth
	// on, backend.rate_limit must key Login (MFV-024) and the key must be an
	// op of a features catalog (FTMFV-001).
	goodLogin  = "# 로그인\n\n## tangdown:주제\n- 이 문서는 `auth` 의 `Login` 이다\n\n## tangdown:참조\n- `error` 는 `tangstd/errors` 에서 참조한다\n- `expression` 은 `tangstd/expression` 에서 참조한다\n\n## tangdown:규칙\n- `요청 있음` 은 {value: 맥락[\"client\"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다\n\n## tangdown:사안\n- `살아 있음` 의 경우에\n  1. `요청 있음` 은 일반 규칙이다\n\n## tangdown:업무\n- `Login` 을 한다면\n  1. `살아 있음` 이 아니면 {code: 503, message: \"Unavailable\"} 로 `error`.`Response` 한다\n"
	goodDDL    = "CREATE TABLE users (\n  id bigint PRIMARY KEY,\n  email text NOT NULL,\n  role text NOT NULL\n);\n"
	goodModels = "-- name: GetUser :one\nSELECT id, email FROM users WHERE id = @id;\n"

	featuresTestdata = "../../pkg/features/testdata/communy.yaml"
	tangdownGozhip      = "../../pkg/tangdown/testdata/gozhip"
	tangdownGozhipEn    = "../../pkg/tangdown/testdata/en/gozhip" // English surface (backend.tangdown: en)
)
