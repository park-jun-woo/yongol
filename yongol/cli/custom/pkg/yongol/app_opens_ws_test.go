//ff:func feature=orchestrator type=test control=sequence
//ff:what TestAppOpensWS — asyncapi를 선언하면 app의 api/asyncapi.yaml을 읽어 ws 문이 열린다. 선언하지 않으면 읽지 않고, 업무가 Frames를 부를 때만 클라이언트 계약이다(그래도 backend.ws가 있거나 다른 중개자면 읽지 않는다)
package yongol

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
)

func TestAppOpensWS(t *testing.T) {
	doc := `asyncapi: 3.1.0
info: {title: T, version: "1.0.0"}
servers:
  main: {host: "127.0.0.1:8090", protocol: ws}
channels:
  relay:
    address: /ws
    messages:
      hello: {payload: {type: object, required: [type], properties: {type: {const: hello}}}}
operations:
  Hello:
    action: receive
    channel: {$ref: '#/channels/relay'}
    messages: [{$ref: '#/channels/relay/messages/hello'}]
`
	files := map[string]string{
		"relay/features.yaml":     accountFeatures,
		"relay/api/asyncapi.yaml": doc,
		"web/features.yaml":       accountFeatures,
		"web/api/openapi.yaml":    accountOpenAPI,
		"manifest.yaml":           strings.Replace(backendManifest, "backend:", "backend:\n  controller: [openapi, asyncapi]", 1) + offFrontend,
	}
	fs := ParseAll(writeTree(t, files))
	relay, web := fs.Apps["relay"], fs.Apps["web"]
	if len(fs.ParseDiagnostics) != 0 || relay.AsyncAPI == nil || relay.Presences[KindAsyncAPI] != SSOTPopulated || web.AsyncAPI != nil {
		t.Fatalf("relay %+v web %+v: %v", relay.Presences, web.Presences, fs.ParseDiagnostics)
	}
	if !relay.Opens(features.DoorWS) || relay.Opens(features.DoorHTTP) || web.Opens(features.DoorWS) {
		t.Errorf("doors: relay %v web %v", relay.Presences, web.Presences)
	}
	files["manifest.yaml"] = backendManifest + offFrontend
	if unused := ParseAll(writeTree(t, files)).Apps["relay"]; unused.AsyncAPI != nil || unused.Features.Mode != features.ModeHTTP {
		t.Error("an undeclared document no flow uses must be left alone")
	}
	files["relay/services/link/Serve.md"] = "# a\n\n## tangdown:주제\n- 이 문서는 `link` 의 `Serve` 이다\n\n## tangdown:참조\n- `메시지` 는 `yongol/async` 에서 참조한다\n\n## tangdown:업무\n- `Serve` 를 한다면\n  1. {address: \"/ws\"} 로 `메시지`.`Frames` 해서 {receive: 맥락[\"receive\"]} 에 쓴다\n"
	if client := ParseAll(writeTree(t, files)).Apps["relay"]; client.AsyncAPI == nil || !client.AsyncAPI.IsSocketClient() || client.Opens(features.DoorWS) {
		t.Error("a flow that takes the frames makes the document the contract of a client")
	}
	files["manifest.yaml"] = strings.Replace(backendManifest, "backend:", "backend:\n  ws: {port: 8090}", 1) + offFrontend
	if meant := ParseAll(writeTree(t, files)).Apps["relay"]; meant.AsyncAPI != nil {
		t.Error("with backend.ws the document is of a server nobody declared: it must not become a client")
	}
	files["manifest.yaml"] = backendManifest + offFrontend
	files["relay/api/asyncapi.yaml"] = strings.Replace(doc, "protocol: ws", "protocol: kafka", 1)
	if broker := ParseAll(writeTree(t, files)); broker.Apps["relay"].AsyncAPI != nil || len(broker.ParseDiagnostics) != 0 {
		t.Error("the undeclared document of another broker must not be read")
	}
}
