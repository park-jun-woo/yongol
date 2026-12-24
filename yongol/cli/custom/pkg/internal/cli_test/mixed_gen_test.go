//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestMixedGen — 복합 프로젝트 하나를 check → gen → go build → 실행: serve 명령이 HTTP에 답하고, 같은 op를 명령으로 불러도 답이 같으며, SIGTERM에 종료 코드 0으로 끝난다
package cli_test

import (
	"bytes"
	"crypto/rand"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestMixedGen(t *testing.T) {
	flow := func(op, refs, steps string) string {
		return "# 업무\n\n## tangdown:주제\n- 이 문서는 `core` 의 `" + op + "` 이다\n\n## tangdown:참조\n" + refs + "\n## tangdown:업무\n- `" + op + "` 를 한다면\n" + steps
	}
	specs := writeTree(t, map[string]string{
		"manifest.yaml":               "apiVersion: yongol/v1\nkind: Project\nmetadata: {name: demo, version: \"0.1.0\"}\nroles: []\nbackend:\n  module: example.org/demo\n  controller: [openapi, opencli]\n  tangdown: ko\n  auth: {type: jwt, secret_env: JWT_SECRET, user_table: users, claims: {ID: \"id:int64\"}}\n  rate_limit: {Login: {rate: 100, period: 1m}}\n  http: {trusted_proxies: [\"10.0.0.0/8\"]}\nfrontend: {enabled: false}\n",
		"dbs/main/users.sql":          goodDDL,
		"tool/features.yaml":          "features:\n  - id: core\n    name: 본체\n    desc: 인사하고 서버를 띄운다\n    ops:\n      - {op: Greet, path: [\"GET /hello/{name}\", tool hello], desc: 인사한다, public: true}\n      - {op: Login, path: POST /login, desc: 로그인한다, public: true}\n      - {op: Serve, path: tool serve, desc: 서버를 띄운다, public: true}\n",
		"tool/api/openapi.yaml":       "openapi: 3.1.0\ninfo: {title: demo, version: \"1.0.0\"}\npaths:\n  /hello/{name}:\n    get:\n      operationId: Greet\n      security: []\n      parameters: [{name: name, in: path, required: true, schema: {type: string, maxLength: 10}}]\n      responses:\n        \"200\": {description: ok, content: {application/json: {schema: {type: object, required: [hello], properties: {hello: {type: string}}}}}}\n  /login:\n    post:\n      operationId: Login\n      security: []\n      responses:\n        \"200\": {description: ok, content: {application/json: {schema: {type: object, required: [hello], properties: {hello: {type: string}}}}}}\n",
		"tool/api/opencli.yaml":       "opencliVersion: 1.0.0-alpha.16\ninfo: {title: Tool, version: \"1.0.0\", binary: tool}\ncommands:\n  tool hello:\n    kind: action\n    x-tangdown: Greet\n    args: [{name: name, type: string, required: true}]\n  tool serve: {kind: action}\n",
		"tool/tests/smoke.hurl":       "GET {{host}}/hello/kim\nHTTP 200\n\nPOST {{host}}/login\nHTTP 200\n",
		"tool/services/core/Greet.md": flow("Greet", "- `response` 는 `tangstd/response` 에서 참조한다\n", "  1. {hello: 맥락[\"request\"][\"name\"]} 로 `response`.`JSON` 한다\n"),
		"tool/services/core/Login.md": flow("Login", "- `response` 는 `tangstd/response` 에서 참조한다\n", "  1. {hello: \"you\"} 로 `response`.`JSON` 한다\n"),
		"tool/services/core/Serve.md": flow("Serve", "- `서버` 는 `yongol/serve` 에서 참조한다\n", "  1. `서버`.`Run` 한다\n"),
	})
	arts := t.TempDir()
	for _, args := range [][]string{{"check", specs}, {"gen", specs, arts}} {
		var stdout, stderr bytes.Buffer
		if code := run(t, args, &stdout, &stderr); code != exitOK {
			t.Fatalf("%v: exit %d\n%s%s", args, code, stdout.String(), stderr.String())
		}
	}
	tool := filepath.Join(arts, "tool")
	hostStep(t, filepath.Join(arts, "backend"), "go", "build", "-o", tool, "./cmd/tool")

	// A free port, given back before the server takes it.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
	l.Close()
	var log bytes.Buffer
	serve := exec.CommandContext(t.Context(), tool, "serve")
	serve.Env = append(os.Environ(), "BACKEND_HTTP_PORT="+port, "JWT_SECRET="+rand.Text()+rand.Text())
	serve.Stdout, serve.Stderr = &log, &log
	if err := serve.Start(); err != nil {
		t.Fatal(err)
	}
	var body []byte
	for deadline := time.Now().Add(10 * time.Second); body == nil && time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if resp, err := http.Get("http://127.0.0.1:" + port + "/hello/kim"); err == nil {
			body, _ = io.ReadAll(resp.Body)
			resp.Body.Close()
		}
	}
	command, err := exec.Command(tool, "hello", "kim").Output()
	if err != nil || strings.TrimSpace(string(body)) != `{"hello":"kim"}` || strings.TrimSpace(string(command)) != `{"hello":"kim"}` {
		t.Errorf("HTTP %q, command %q (%v)", body, command, err)
	}
	if err := serve.Process.Signal(syscall.SIGTERM); err != nil {
		t.Error(err)
	}
	if err := serve.Wait(); err != nil {
		t.Errorf("serve after SIGTERM: %v\n%s", err, log.String())
	}
}
