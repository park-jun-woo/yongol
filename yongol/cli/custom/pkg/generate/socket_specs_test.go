//ff:func feature=generate type=test-helper control=iteration dimension=1
//ff:what socketSpecs — 이름으로 고른 app들과 manifest 조각으로 명세를 써서 읽는다(web HTTP, relay 토큰·인증서, agents 인증서만, staff 역할, open 공개, broker 클라이언트, tool 명령)
package generate

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// socketSpecs writes and reads a project of the named apps. backend is the
// rest of the manifest's backend block (flow style lines, indented by two).
// It returns the project and its artifacts folder.
func socketSpecs(t *testing.T, backend string, apps ...string) (*yongol.Fullstack, string) {
	t.Helper()
	flow := func(op, refs, step string) string {
		return "# 업무\n\n## tangdown:주제\n- 이 문서는 `core` 의 `" + op + "` 이다\n\n## tangdown:참조\n" + refs + "\n## tangdown:업무\n- `" + op + "` 를 한다면\n  1. " + step + "\n"
	}
	answer := func(op string) string {
		return flow(op, "- `response` 는 `tangstd/response` 에서 참조한다\n", `{id: 맥락["current-claim"]["id"], cert-uri: 맥락["client"]["cert-uri"]} 로 `+"`response`.`JSON` 한다")
	}
	const token, cert = "{type: http, scheme: bearer}", "{type: X509}"
	all := map[string]map[string]string{
		"web":    {"api/openapi.yaml": securedOpenAPI},
		"relay":  {"api/asyncapi.yaml": asyncDoc("wss", "["+token+", "+cert+"]", "Relay"), "services/core/Relay.md": answer("Relay")},
		"agents": {"api/asyncapi.yaml": asyncDoc("wss", "["+cert+"]", "Agent"), "services/core/Agent.md": answer("Agent")},
		"staff":  {"api/asyncapi.yaml": asyncDoc("wss", "["+token+"]", "Staff"), "services/core/Staff.md": answer("Staff")},
		"open":   {"api/asyncapi.yaml": asyncDoc("ws", "[]", "Open"), "services/core/Open.md": answer("Open")},
		"broker": {"api/asyncapi.yaml": "asyncapi: 3.1.0\ninfo: {title: t, version: \"1\"}\nservers:\n  main: {host: \"broker:9092\", protocol: kafka}\n"},
		"tool": {
			"api/opencli.yaml":       "opencliVersion: 1.0.0-alpha.16\ninfo: {title: Tool, binary: tool, version: 1.0.0}\ncommands:\n  tool serve: {kind: action}\n",
			"services/core/Serve.md": flow("Serve", "- `서버` 는 `yongol/serve` 에서 참조한다\n", "`서버`.`Run` 한다"),
		},
		"plain": {
			"api/opencli.yaml":       "opencliVersion: 1.0.0-alpha.16\ninfo: {title: Plain, binary: plain, version: 1.0.0}\ncommands:\n  plain hello: {kind: action}\n",
			"services/core/Hello.md": flow("Hello", "- `response` 는 `tangstd/response` 에서 참조한다\n", "{hello: \"you\"} 로 `response`.`JSON` 한다"),
		},
	}
	files := map[string]string{"specs/manifest.yaml": "apiVersion: yongol/v1\nkind: Project\nmetadata: {name: demo, version: \"0.1.0\"}\nroles: [{id: staff, desc: 직원}]\nfrontend: {enabled: false}\nbackend:\n  module: example.org/demo\n  tangdown: ko\n" + backend}
	for _, app := range apps {
		limits := map[string]string{"staff": ", roles: [staff], domains: [localhost]"}[app]
		files["specs/manifest.yaml"] += app + ": {route_prefix: /" + app + limits + "}\n"
		files["specs/"+app+"/features.yaml"] = "features: []\n"
		for name, src := range all[app] {
			files["specs/"+app+"/"+name] = src
		}
	}
	dir := writeTree(t, files)
	fs := yongol.ParseAll(filepath.Join(dir, "specs"))
	for _, d := range fs.ParseDiagnostics {
		t.Log(d.String())
	}
	if len(fs.ParseDiagnostics) > 0 {
		t.FailNow()
	}
	return fs, filepath.Join(dir, "arts")
}
