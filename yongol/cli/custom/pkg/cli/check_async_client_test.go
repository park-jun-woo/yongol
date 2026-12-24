//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestCheckAsyncClient — asyncapi를 열지 않는 app의 wss 문서는 클라이언트 계약이다: 바른 명세는 깨끗하고, 한 곳을 깨뜨리면 서버 문서와 같은 코드가 나며, 서버를 열려다 선언을 빠뜨린 명세는 조용히 지나가지 않는다
package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestCheckAsyncClient(t *testing.T) {
	const (
		man, feat, doc, link = "manifest.yaml", "worker/features.yaml", "worker/api/asyncapi.yaml", "worker/custom/pkg/link/link.go"
		work, cancel, serve  = "worker/services/job/Work.md", "worker/services/job/Cancel.md", "worker/services/link/Serve.md"
		security             = "\n    security: [{$ref: '#/components/securitySchemes/certificate'}]"
	)
	from := filepath.Join("..", "generate", "testdata")
	specs := map[string]string{}
	for name, file := range map[string]string{man: "", feat: "", doc: "", work: "", cancel: "", serve: "", "worker/api/opencli.yaml": "", "worker/services/job/Accepted.md": "", link: "client_link.go.txt", "worker/custom/go.mod": "client_go.mod.txt"} {
		if file == "" {
			file = filepath.Join("client", name)
		}
		src, err := os.ReadFile(filepath.Join(from, file))
		if err != nil {
			t.Fatal(err)
		}
		specs[name] = string(src)
	}
	for _, c := range []struct {
		name string
		edit []string // file, from, to; repeated
		want string   // the codes, space separated
		text string
	}{
		{"good", nil, "", ""},
		{"op without operation", []string{feat, "op: Accepted, path", "op: Taken, path"}, "FTAAV-001 FTAAV-001 YGV-033", "has no receive operation of that name"},
		{"public op", []string{feat, "desc: 중개자가 발행을 접수했다", "desc: 중개자가 발행을 접수했다, public: true"}, "FTAAV-002", "public: true"},
		{"unknown request key", []string{cancel, `["request"]["id"]`, `["request"]["key"]`}, "AATGV-002", `request["key"]`},
		{"answer without a required property", []string{work, `{payload: {outcome: "done", job: 맥락["request"]["payload"]}}`, `{topic: "work.done"}`}, "AATGV-003", "required property payload"},
		{"answer with another topic", []string{work, `{payload: {outcome`, `{topic: "work.canceled", payload: {outcome`}, "AATGV-003", "work.done"},
		{"unknown send property", []string{cancel, `payload: {id:`, `payload: {key:`}, "AATGV-004 AATGV-004", `"key" is not a property`},
		{"send without payload", []string{cancel, `{payload: {id: 맥락["request"]["id"]}} 로 `, ""}, "AATGV-004", "without payload"},
		{"send to a connection", []string{cancel, `{payload: {id`, `{to: "a", payload: {id`}, "YGV-034", `"to"`},
		{"frames not told apart", []string{doc, "topic: {const: work.canceled}", "topic: {const: work.requested}"}, "AAV-011", ""},
		{"server that lacks asyncapi and backend.ws", []string{serve, `{address: "/ws"} 로 `, `{address: "/other"} 로 `}, "AAV-003", "backend.controller does not declare asyncapi"},
		{"server that refuses", []string{doc, "    address: /ws\n", "    address: /ws\n    x-yongol-error: accepted\n"}, "AAV-003", "refusal of a server"},
		{"server that lacks asyncapi", []string{man, "  tangdown: ko\n", "  tangdown: ko\n  ws: {port: 8443}\n"}, "FTOCV-001 FTOCV-001 FTOCV-001 MFV-080 YGV-034 YGV-034", "does not declare asyncapi"},
		{"no security", []string{doc, security, "", doc, "  securitySchemes:\n    certificate: {type: X509}\n", ""}, "FTAAV-002 FTAAV-002 FTAAV-002", "has no security"},
		{"another broker", []string{doc, "protocol: wss", "protocol: kafka"}, "FTAAV-001 FTAAV-001 FTAAV-001 YGV-034 YGV-034", "its app has no api/asyncapi.yaml"},
		{"sends without Frames", []string{serve, `{address: "/ws"} 로 ` + "`메시지`.`Frames`", `{payload: {worker-name: "w"}} 로 ` + "`메시지`.`Started`"}, "FTAAV-001 FTAAV-001 FTAAV-001 YGV-034 YGV-034", "or backend.controller does not declare asyncapi"},
		{"broken document", []string{doc, "asyncapi: 3.1.0", "asyncapi: ["}, "AAP-002", ""},
		{"nobody takes the frames", []string{serve, `{address: "/ws"} 로 ` + "`메시지`.`Frames`", `{to: "a", payload: {id: "b"}} 로 ` + "`메시지`.`Ack`", cancel, "{payload: {id", `{to: "a", payload: {id`}, "FTAAV-001 FTAAV-001 FTAAV-001 YGV-034 YGV-034", "or backend.controller does not declare asyncapi"},
	} {
		dir := writeTree(t, editedSpecs(t, specs, c.edit))
		ds := checkAll(yongol.ParseAll(dir), "")
		got := strings.Fields(strings.ReplaceAll(codesText(ds), ",", " "))
		slices.Sort(got)
		if strings.Join(got, " ") != c.want || !strings.Contains(codesMessages(ds), c.text) {
			t.Errorf("%s: want %q with %q, got %v", c.name, c.want, c.text, ds)
		}
	}
	dir := writeTree(t, editedSpecs(t, specs, []string{doc, "    address: /ws\n", "    address: /ws\n    x-yongol-error: accepted\n"}))
	if got := codesText(checkAsyncAPI(dir, true, checkOptions{})); got != "AAV-003" {
		t.Errorf("the specs folder says which side the app is: %s", got)
	}
	if got := codesText(checkAsyncAPI(filepath.Join(dir, doc), false, checkOptions{})); strings.Contains(got, "AAV-003") {
		t.Errorf("a file alone is read as a server: %s", got)
	}
}
