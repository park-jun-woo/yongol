//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestCheckAsyncUnused — asyncapi를 열지도 클라이언트로 쓰지도 않는 app의 api/asyncapi.yaml은 읽지 않는다: 서버 문서, 깨진 문서, 서버를 적지 않은 문서 모두 진단이 없고 문서가 없는 것과 같다. asyncapi check는 서버 문서로 본다
package cli

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/asyncapi"
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestCheckAsyncUnused(t *testing.T) {
	_, server, _ := strings.Cut(asyncapi.Grammar, "```yaml ok api/asyncapi.yaml\n")
	server, _, _ = strings.Cut(server, "```")
	if !strings.Contains(server, "x-yongol-error") {
		t.Fatal("the server document has no x-yongol-error")
	}
	for name, c := range map[string]struct{ doc, alone string }{
		"server":     {server, ""},
		"broken":     {"asyncapi: [\n", "AAP-002"},
		"no servers": {"asyncapi: 3.1.0\ninfo: {title: t, version: \"1\"}\n", "AAV-003"},
	} {
		dir := writeTree(t, map[string]string{
			"manifest.yaml":              "apiVersion: yongol/v1\nkind: Project\nmetadata: {name: tool, version: '0.1.0'}\nroles: []\nbackend: {module: example.org/tool, controller: opencli, tangdown: ko}\nfrontend: {enabled: false}\n",
			"tool/features.yaml":         "features:\n  - id: room\n    name: 방\n    desc: 방\n    ops:\n      - {op: Tell, path: tool say, desc: 말, public: true}\n",
			"tool/api/opencli.yaml":      strings.NewReplacer("binary: relay", "binary: tool", "relay serve", "tool say", "Serve", "Tell").Replace(asyncSpecs["relay/api/opencli.yaml"]),
			"tool/services/room/Tell.md": "# 말\n\n## tangdown:주제\n- 이 문서는 `room` 의 `Tell` 이다\n\n## tangdown:참조\n- `응답` 은 `tangstd/response` 에서 참조한다\n\n## tangdown:업무\n- `Tell` 을 한다면\n  1. {ok: true} 로 `응답`.`JSON` 한다\n",
			"tool/api/asyncapi.yaml":     c.doc,
		})
		fs := yongol.ParseAll(dir)
		if ds := checkAll(fs, ""); len(ds) > 0 {
			t.Errorf("%s: %v", name, ds)
		}
		if a := fs.Apps["tool"]; a.AsyncAPI != nil || a.Features.Mode != features.ModeCLI || len(a.Hosts(nil)) != 0 {
			t.Errorf("%s: the document was read: %+v", name, a)
		}
		if got := codesText(checkAsyncAPI(dir, true, checkOptions{})); got != c.alone {
			t.Errorf("%s: asyncapi check: got %q, want %q", name, got, c.alone)
		}
	}
}
