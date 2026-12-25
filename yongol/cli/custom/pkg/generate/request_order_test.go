//ff:func feature=generate type=test control=sequence
//ff:what TestGeneratedRequestOrder — 생성한 HTTP 서버가 횟수 제한과 인증(JWT·쿠키·프로젝트가 찾는 Bearer 키·역할)을 본문을 읽기 전에 하고, 본문이 메모리 자리를 나눠 쓴다(testdata/request_order_test.go.txt). OnHTTP가 핸들러를 감싸고, 등록하지 않으면 그대로다(testdata/http_hook_test.go.txt). 끝의 /는 그 경로만 받는다(testdata/trailing_slash_test.go.txt)
package generate

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestGeneratedRequestOrder(t *testing.T) {
	if testing.Short() {
		t.Skip("generated backend")
	}
	if _, err := exec.LookPath("oapi-codegen"); err != nil {
		t.Skip("oapi-codegen not on PATH")
	}
	const body = "      requestBody: {required: true, content: {application/json: {schema: {type: object, required: [name], properties: {name: {type: string}, data: {}}}}}}\n      responses: {\"204\": {description: ok}}\n"
	const schemes = "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\nsecurity: [{jwt: []}]\ncomponents:\n  securitySchemes:\n    jwt: {type: http, scheme: bearer, bearerFormat: JWT}\n    key: {type: http, scheme: bearer, bearerFormat: tmk1_}\npaths:\n"
	files := map[string]string{
		"specs/manifest.yaml":      "apiVersion: yongol/v1\nkind: Project\nmetadata: {name: demo, version: \"0.1.0\"}\nroles: [{id: staff, desc: 직원}]\nfrontend: {enabled: false}\nbackend:\n  module: example.org/demo\n  controller: [openapi, opencli]\n  tangdown: ko\n  auth: {type: jwt, mode: hybrid, user_table: users, claims: {ID: \"id:string\", Role: \"role:string\"}}\n  rate_limit: {Login: {rate: 1000, period: 1m}, Few: {rate: 1, period: 1h}}\n  http: {body_limit: 1MiB, overrides: {Small: {body_limit: 32B}}}\nstaff: {route_prefix: /staff, roles: [staff]}\n",
		"specs/door/features.yaml": "features: []\n",
		"specs/door/api/openapi.yaml": schemes +
			"  /login:\n    post:\n      operationId: Login\n      security: []\n" + body +
			"  /few:\n    post:\n      operationId: Few\n" + body +
			"  /small:\n    post:\n      operationId: Small\n      security: []\n" + body +
			"  /me:\n    post:\n      operationId: Me\n" + body +
			"  /keys:\n    post:\n      operationId: Keyed\n      security: [{key: []}]\n" + body +
			"  /scoped:\n    post:\n      operationId: Scoped\n      security: [{key: [write]}]\n" + body +
			"  /both/{id}:\n    parameters: [{name: id, in: path, required: true, schema: {type: string}}]\n    post:\n      operationId: Both\n      security: [{jwt: []}, {key: []}]\n" + body +
			"  /both/fixed:\n    post:\n      operationId: Fixed\n      security: []\n" + body +
			"  /wait:\n    get:\n      operationId: Wait\n      security: []\n      responses: {\"204\": {description: ok}}\n" +
			"  /:\n    get:\n      operationId: Root\n      security: []\n      responses: {\"204\": {description: ok}}\n" +
			"  /front:\n    get:\n      operationId: Front\n      security: []\n      responses: {\"204\": {description: ok}}\n" +
			"  /front/:\n    get:\n      operationId: FrontSlash\n      responses: {\"204\": {description: ok}}\n" +
			"  /alone/:\n    get:\n      operationId: Alone\n      security: []\n      responses: {\"204\": {description: ok}}\n" +
			"  /items/{id}/:\n    parameters: [{name: id, in: path, required: true, schema: {type: string}}]\n    get:\n      operationId: Item\n      security: []\n      responses: {\"204\": {description: ok}}\n",
		"specs/staff/features.yaml":         "features: []\n",
		"specs/staff/api/openapi.yaml":      schemes + "  /post:\n    post:\n      operationId: StaffPost\n" + body,
		"specs/tool/features.yaml":          "features: []\n",
		"specs/tool/api/opencli.yaml":       "opencliVersion: 1.0.0-alpha.16\ninfo: {title: Tool, binary: tool, version: 1.0.0}\ncommands:\n  tool serve: {kind: action}\n",
		"specs/tool/services/core/Serve.md": "# 업무\n\n## tangdown:주제\n- 이 문서는 `core` 의 `Serve` 이다\n\n## tangdown:참조\n- `서버` 는 `yongol/serve` 에서 참조한다\n\n## tangdown:업무\n- `Serve` 를 한다면\n  1. `서버`.`Run` 한다\n",
	}
	generated := func(files map[string]string) (string, error) {
		dir := writeTree(t, files)
		fs := yongol.ParseAll(filepath.Join(dir, "specs"))
		if len(fs.ParseDiagnostics) > 0 {
			t.Fatal(fs.ParseDiagnostics)
		}
		return filepath.Join(dir, "arts", "backend"), Generate(fs, filepath.Join(dir, "arts"))
	}
	dir, err := generated(files)
	if err != nil {
		t.Fatal(err)
	}
	placeFile(t, "request_order_test.go.txt", filepath.Join(dir, "internal", "serve", "order_test.go"))
	placeFile(t, "request_body_test.go.txt", filepath.Join(dir, "internal", "serve", "body_test.go"))
	placeFile(t, "http_hook_test.go.txt", filepath.Join(dir, "internal", "serve", "hook_test.go"))
	placeFile(t, "trailing_slash_test.go.txt", filepath.Join(dir, "internal", "serve", "slash_test.go"))
	goIn(t, dir, nil, "test", "-mod=mod", "-count=1", "-timeout=60s", "./internal/serve")
	goIn(t, dir, nil, "vet", "-mod=mod", "./internal/...", "./cmd/...")

	door := "specs/door/api/openapi.yaml"
	files[door] = strings.Replace(files[door], "bearerFormat: tmk1_", "bearerFormat: tmk2_", 1)
	files["specs/staff/api/openapi.yaml"] = strings.Replace(files["specs/staff/api/openapi.yaml"], "operationId: StaffPost\n", "operationId: StaffPost\n      security: [{key: []}]\n", 1)
	if _, err := generated(files); err == nil || !strings.Contains(err.Error(), "different prefixes") || errors.Is(err, exec.ErrNotFound) {
		t.Errorf("two prefixes: %v", err)
	}
}
