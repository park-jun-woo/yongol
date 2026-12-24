package yongol

// Test inputs of a small backend-only project that every SSOT package
// parses with no diagnostic.
const (
	backendManifest = `apiVersion: yongol/v1
kind: Project
metadata:
  name: account
roles: []
backend:
  module: example.com/account
  tangdown: ko
  auth:
    type: jwt
    user_table: users
    claims:
      ID: id:int64
  rate_limit:
    Login: {rate: 5, period: 1m}
  http:
    trusted_proxies: ["127.0.0.1"]
`
	offFrontend = "frontend:\n  enabled: false\n"
	onFrontend  = "frontend:\n  enabled: true\n  lang: typescript\n  framework: react\n"

	accountFeatures = `tables:
  users:
    name: 회원
features:
  - id: account
    name: 계정
    desc: 내 정보를 본다
    ops:
      - op: GetMe
        path: GET /me
        desc: 내 정보를 본다
        data: {users: R}
`
	accountOpenAPI = `openapi: 3.1.0
info:
  title: account
  version: 1.0.0
paths:
  /me:
    get:
      operationId: GetMe
      responses:
        "200":
          description: ok
`
	accountDDL    = "CREATE TABLE users (\n  id bigint PRIMARY KEY,\n  email text NOT NULL\n);\n"
	accountModels = "-- name: UserFindByID :one\nSELECT id, email FROM users WHERE id = @id;\n"
	accountHurl   = "GET http://localhost:8080/me\nHTTP 401\n"
	accountGetMe  = "# 내 정보\n\n## tangdown:주제\n- 이 문서는 `account` 의 `GetMe` 이다\n\n## tangdown:참조\n- `모델` 은 `yongol/model` 에서 참조한다\n- `error` 는 `tangstd/errors` 에서 참조한다\n- `expression` 은 `tangstd/expression` 에서 참조한다\n\n## tangdown:규칙\n- `회원 있음` 은 {value: 맥락[\"users\"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다\n\n## tangdown:사안\n- `회원 확인` 의 경우에\n  1. `회원 있음` 은 일반 규칙이다\n\n## tangdown:업무\n- `GetMe` 를 한다면\n  1. {id: 맥락[\"current-claim\"][\"id\"]} 로 `모델`.`UserFindByID` 해서 {result: 맥락[\"users\"]} 에 쓴다\n  2. `회원 확인` 이 아니면 {code: 404, message: \"User not found\"} 로 `error`.`Response` 한다\n"
	accountPay    = "package pay\n\nimport \"github.com/tangine/tangine/go/pkg/tangine\"\n\n// Charge is a do function.\nfunc Charge(ctx tangine.Context, backing tangine.Backing) error { backing.Set(\"receipt\", \"r\"); return nil }\n\n// Funcs registers the functions TANGDOWN may call.\nvar Funcs = tangine.Registry{\"Charge\": {Fn: Charge, Usage: \"in: {}\"}}\n"
)

// accountFiles is the whole backend-only project with one app folder
// account/, relative path → content.
var accountFiles = map[string]string{
	"manifest.yaml":                     backendManifest + offFrontend,
	"account/features.yaml":             accountFeatures,
	"account/api/openapi.yaml":          accountOpenAPI,
	"dbs/main/users.sql":                accountDDL,
	"dbs/main/models/account/users.sql": accountModels,
	"account/services/account/GetMe.md": accountGetMe,
	"account/tests/smoke.hurl":          accountHurl,
	"internal/pay/pay.go":               accountPay,
}
