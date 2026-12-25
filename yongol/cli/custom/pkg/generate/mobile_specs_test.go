//ff:func feature=generate type=test-helper control=iteration dimension=1
//ff:what mobileSpecs — OpenAPI·AsyncAPI가 있는 app phone(모바일 targets, 비면 mobile 블록 없음)과 모바일이 없는 app door의 명세에 files(경로 → 내용)를 더해 쓰고 읽는다
package generate

import (
	"maps"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// mobileSpecs writes and reads a project without a Go backend. targets is
// the flow list content of phone.mobile.targets; empty leaves the mobile
// block out. files are added to the specs folder, over the ones written
// here. The specs folder is the SpecsDir of the result.
func mobileSpecs(t *testing.T, targets string, files map[string]string) *yongol.Fullstack {
	t.Helper()
	phone := "phone:\n  route_prefix: /phone\n"
	if targets != "" {
		phone += "  mobile: {targets: [" + targets + "], application_id: com.example.phone, origin: \"https://gateway.example\"}\n"
	}
	all := map[string]string{
		"manifest.yaml":           "apiVersion: yongol/v1\nkind: Project\nmetadata: {name: demo, version: \"0.1.0\"}\nroles: []\nfrontend: {enabled: false}\nbackend: {controller: [openapi, asyncapi], tangdown: ko}\n" + phone + "door: {route_prefix: /door}\n",
		"phone/features.yaml":     "features: []\n",
		"phone/api/openapi.yaml":  mobileOpenAPI,
		"phone/api/asyncapi.yaml": mobileAsyncAPI,
		"phone/tests/status.hurl": "GET {{host}}/phone/status\nHTTP 200\n",
		"door/features.yaml":      "features: []\n",
		"door/api/openapi.yaml":   "openapi: 3.1.0\ninfo: {title: door, version: \"1\"}\npaths:\n  /knock:\n    get:\n      operationId: Knock\n      security: []\n      responses: {\"204\": {description: ok}}\n",
	}
	maps.Copy(all, files)
	fs := yongol.ParseAll(writeTree(t, all))
	for _, d := range fs.ParseDiagnostics {
		t.Error(d.String())
	}
	if t.Failed() {
		t.FailNow()
	}
	return fs
}
