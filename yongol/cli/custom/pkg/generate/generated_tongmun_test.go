//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestGeneratedTongmun — backend.auth.type: tongmun인 서버를 openapi만으로도 opencli와 함께로도 생성해 빌드하고, JWT 없이 헤더로 인증하고 로그에 쿼리·헤더·panic 값을 남기지 않는지 본다(testdata/tongmun_test.go.txt)
package generate

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestGeneratedTongmun(t *testing.T) {
	if testing.Short() {
		t.Skip("generated backend")
	}
	if _, err := exec.LookPath("oapi-codegen"); err != nil {
		t.Skip("oapi-codegen not on PATH")
	}
	const email = "{name: X-Tongmun-Email, in: header, required: true, schema: {type: string}}"
	const services = "{name: X-Tongmun-Services, in: header, required: true, schema: {type: string}}"
	const answer = "      responses: {\"204\": {description: ok}}\n"
	web := map[string]string{
		"specs/door/features.yaml": "features: []\n",
		"specs/door/api/openapi.yaml": "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n" +
			"  /me:\n    post:\n      operationId: Me\n      parameters: [" + email + "]\n      requestBody: {required: true, content: {application/json: {schema: {type: object, required: [name], properties: {name: {type: string}}}}}}\n" + answer +
			"  /home:\n    get:\n      operationId: Home\n      parameters: [" + email + ", " + services + "]\n" + answer +
			"  /plain:\n    get:\n      operationId: Plain\n      security: []\n" + answer,
	}
	tool := map[string]string{
		"specs/tool/features.yaml":          "features: []\n",
		"specs/tool/api/opencli.yaml":       "opencliVersion: 1.0.0-alpha.16\ninfo: {title: Tool, binary: tool, version: 1.0.0}\ncommands:\n  tool serve: {kind: action}\n",
		"specs/tool/services/core/Serve.md": "# 업무\n\n## tangdown:주제\n- 이 문서는 `core` 의 `Serve` 이다\n\n## tangdown:참조\n- `서버` 는 `yongol/serve` 에서 참조한다\n\n## tangdown:업무\n- `Serve` 를 한다면\n  1. `서버`.`Run` 한다\n",
	}
	for controller, more := range map[string]map[string]string{"openapi": nil, "[openapi, opencli]": tool} {
		files := maps.Clone(web)
		maps.Copy(files, more)
		files["specs/manifest.yaml"] = "apiVersion: yongol/v1\nkind: Project\nmetadata: {name: demo, version: \"0.1.0\"}\nroles: []\nfrontend: {enabled: false}\nbackend:\n  module: example.org/demo\n  controller: " + controller + "\n  tangdown: ko\n  auth: {type: tongmun}\n"
		root := writeTree(t, files)
		specs := yongol.ParseAll(filepath.Join(root, "specs"))
		if len(specs.ParseDiagnostics) > 0 {
			t.Fatal(specs.ParseDiagnostics)
		}
		if err := Generate(specs, filepath.Join(root, "arts")); err != nil {
			t.Fatal(err)
		}
		dir := filepath.Join(root, "arts", "backend")
		if _, err := os.Stat(filepath.Join(dir, "internal", "middleware", "auth.go")); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: the JWT middleware was written (%v)", controller, err)
		}
		entry := filepath.Join(dir, "cmd", "main.go")
		if more == nil {
			placeFile(t, "oplog_test.go.txt", filepath.Join(dir, "internal", "oplog", "oplog_test.go"))
			goIn(t, dir, nil, "test", "-mod=mod", "-count=1", "-timeout=20s", "./internal/oplog")
		}
		if more != nil {
			entry = filepath.Join(dir, "internal", "serve", "http.go")
			placeFile(t, "tongmun_test.go.txt", filepath.Join(dir, "internal", "serve", "tongmun_test.go"))
			goIn(t, dir, nil, "test", "-mod=mod", "-count=1", "-timeout=60s", "./internal/serve")
		}
		src, err := os.ReadFile(entry)
		if err != nil || !strings.Contains(string(src), "middleware.Tongmun(),") || strings.Contains(string(src), "tangauth") || strings.Contains(string(src), "__Host-csrf") {
			t.Errorf("%s: %v\n%s", controller, err, src)
		}
		if s := string(src); !strings.Contains(s, "observe(\"http\"), recovery())") || strings.Contains(s, "gin.Logger()") || strings.Contains(s, `"err", err, "stack"`) {
			t.Errorf("%s: the log may show a query, a header or the value of a panic\n%s", controller, s)
		}
		goIn(t, dir, nil, "vet", "-mod=mod", "./internal/...", "./cmd/...")
	}
}
