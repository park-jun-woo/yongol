//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestCheckAsyncUnread — asyncapi.yaml에 진단이 있으면 그 app의 yongol/async 참조는 보지 않고, 다른 패키지와 문서 없는 다른 app의 YGV-034는 그대로 난다. 선언하지 않은 계약은 그렇다고 말한다
package cli

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckAsyncUnread(t *testing.T) {
	const (
		man, doc, say = "manifest.yaml", "relay/api/asyncapi.yaml", "relay/services/room/Say.md"
		ws            = "  ws:\n    port: 8443\n    tls: {cert_env: WS_CERT, key_env: WS_KEY, client_ca_env: WS_CA}\n"
		see           = "- `알림` 은 `yongol/async` 에서 참조한다\n"
	)
	old := []string{doc, "asyncapi: 3.1.0", "asyncapi: 3.0.0"}
	two := maps.Clone(asyncSpecs)
	two["tool/api/opencli.yaml"] = strings.NewReplacer("binary: relay", "binary: tool", "relay serve", "tool say", "Serve", "Tell").Replace(asyncSpecs["relay/api/opencli.yaml"])
	two["tool/features.yaml"] = "features:\n  - id: room\n    name: 방\n    desc: 방\n    ops:\n      - {op: Tell, path: tool say, desc: 말}\n"
	two["tool/services/room/Tell.md"] = strings.NewReplacer("`Say`", "`Tell`", `맥락["request"]["to"]`, `"a"`, `맥락["request"]["body"]`, `"b"`).Replace(asyncSpecs[say])
	for _, c := range []struct {
		name  string
		specs map[string]string
		edit  []string
		want  string
		text  string
	}{
		{"broken document", asyncSpecs, old, "AAP-006", ""},
		{"broken document and another package", asyncSpecs, slices.Concat(old, []string{say, see, see + "- `없음` 은 `consumer/pkg/none` 에서 참조한다\n"}), "AAP-006 YGV-034", "consumer/pkg/none"},
		{"broken document and another app", two, old, "AAP-006 YGV-034", "or backend.controller does not declare asyncapi"},
		{"undeclared contract", asyncSpecs, []string{man, "[opencli, asyncapi]", "[opencli, openapi]", man, ws, ""}, "AAV-003 YGV-034 YGV-034", "backend.controller does not declare asyncapi, so this app is a client"},
		{"undeclared contract with its listener", asyncSpecs, []string{man, "[opencli, asyncapi]", "[opencli, openapi]"}, "FTAAV-001 FTAAV-001 YGV-034", "its app has no api/asyncapi.yaml, or backend.controller does not declare asyncapi"},
	} {
		ds := checkAll(yongol.ParseAll(writeTree(t, editedSpecs(t, c.specs, c.edit))), "")
		ds = slices.DeleteFunc(ds, func(d diagnostic.Diagnostic) bool { return strings.HasPrefix(d.Code, "MF") })
		got := strings.Fields(strings.ReplaceAll(codesText(ds), ",", " "))
		slices.Sort(got)
		if strings.Join(got, " ") != c.want || !strings.Contains(codesMessages(ds), c.text) {
			t.Errorf("%s: want %q with %q, got %v", c.name, c.want, c.text, ds)
		}
	}
}
