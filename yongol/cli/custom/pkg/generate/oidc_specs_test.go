//ff:func feature=generate type=test-helper control=iteration dimension=1
//ff:what oidcSpecs — 외부 로그인 명세를 써서 읽는다(app web: Login 시작·OidcCallback·Me). cookie면 콜백이 세션 쿠키와 302로, 아니면 JSON으로 답한다. rest는 manifest backend의 나머지, more는 더할 파일
package generate

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

const oidcOpenAPI = `openapi: 3.1.0
info: {title: t, version: "1"}
security: [{session: []}]
components:
  securitySchemes:
    session: SCHEME
  responses:
    Error: {description: no, content: {application/json: {schema: {type: object, required: [code, error], properties: {code: {type: string}, error: {type: string}}}}}}
paths:
  /start:
    get:
      operationId: Login
      security: []
      responses:
        "302": {description: go, headers: {Location: {schema: {type: string}}}}
        "502": {$ref: "#/components/responses/Error"}
  /callback:
    get:
      operationId: OidcCallback
      security: []
      parameters:
        - {name: code, in: query, schema: {type: string}}
        - {name: state, in: query, schema: {type: string}}
      responses:
        ANSWER
        "401": {$ref: "#/components/responses/Error"}
        "502": {$ref: "#/components/responses/Error"}
  /me:
    get:
      operationId: Me
      responses:
        "200": {description: ok, content: {application/json: {schema: {type: object, required: [email], properties: {email: {type: string}}}}}}
        "401": {$ref: "#/components/responses/Error"}
`

// oidcSpecs writes and reads a project that signs in with issuer. It
// returns the project and its artifacts folder.
func oidcSpecs(t *testing.T, issuer string, cookie bool, rest string, more map[string]string) (*yongol.Fullstack, string) {
	t.Helper()
	flow := func(op, steps string) string {
		return "# 업무\n\n## tangdown:주제\n- 이 문서는 `auth` 의 `" + op + "` 이다\n\n## tangdown:참조\n- `외부` 는 `yongol/oidc` 에서 참조한다\n- `인증` 은 `tangstd/auth` 에서 참조한다\n- `응답` 은 `tangstd/response` 에서 참조한다\n\n## tangdown:업무\n- `" + op + "` 를 한다면\n" + steps
	}
	mode, scheme := "bearer", "{type: http, scheme: bearer}"
	answer := `"200": {description: ok, content: {application/json: {schema: {type: object, required: [access_token], properties: {access_token: {type: string}}}}}}`
	last := "  3. {access-token: 맥락[\"token\"]} 로 `응답`.`JSON` 한다\n"
	if cookie {
		mode, scheme = "cookie", "{type: apiKey, in: cookie, name: __Host-access_token}"
		answer = `"302": {description: go, headers: {Location: {schema: {type: string}}}}`
		last = "  3. {name: \"__Host-access_token\", value: 맥락[\"token\"], max-age: 900, path: \"/\", secure: true, http-only: true, same-site: \"Lax\"} 로 `응답`.`Cookie` 한다\n  4. {location: \"/home\"} 로 `응답`.`Redirect` 한다\n"
	}
	files := map[string]string{
		"specs/manifest.yaml": "apiVersion: yongol/v1\nkind: Project\nmetadata: {name: demo, version: \"0.1.0\"}\nroles: []\nfrontend: {enabled: false}\nbackend:\n  module: example.org/demo\n  tangdown: ko\n  rate_limit: {Login: {rate: 100, period: 1m}}\n  auth:\n    type: jwt\n    user_table: users\n    mode: " + mode +
			"\n    claims: {ID: \"id:int64\", Email: \"email:string\"}\n    oidc: {issuer: \"" + issuer + "\", client_id_env: OIDC_CLIENT_ID, client_secret_env: OIDC_CLIENT_SECRET, redirect_url_env: OIDC_REDIRECT_URL, allowed_emails_env: OIDC_ALLOWED_EMAILS}\n" + rest,
		"specs/web/features.yaml":                 "features: []\n",
		"specs/web/api/openapi.yaml":              strings.NewReplacer("SCHEME", scheme, "ANSWER", answer).Replace(oidcOpenAPI),
		"specs/web/services/auth/Login.md":        flow("Login", "  1. `외부`.`Start` 해서 {location: 맥락[\"location\"]} 에 쓴다\n  2. {location: 맥락[\"location\"]} 로 `응답`.`Redirect` 한다\n"),
		"specs/web/services/auth/Me.md":           flow("Me", "  1. {email: 맥락[\"current-claim\"][\"email\"]} 로 `응답`.`JSON` 한다\n"),
		"specs/web/services/auth/OidcCallback.md": flow("OidcCallback", "  1. {code: 맥락[\"request\"][\"code\"], state: 맥락[\"request\"][\"state\"]} 로 `외부`.`Finish` 해서 {identity: 맥락[\"who\"]} 에 쓴다\n  2. {claims: {id: 1, email: 맥락[\"who\"][\"email\"]}} 로 `인증`.`IssueToken` 해서 {access-token: 맥락[\"token\"]} 에 쓴다\n"+last),
	}
	for name, src := range more {
		files["specs/"+name] = src
	}
	dir := writeTree(t, files)
	fs := yongol.ParseAll(filepath.Join(dir, "specs"))
	if len(fs.ParseDiagnostics) > 0 {
		t.Fatal(fs.ParseDiagnostics)
	}
	return fs, filepath.Join(dir, "arts")
}
