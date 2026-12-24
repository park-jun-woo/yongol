//ff:func feature=orchestrator type=test control=sequence
//ff:what TestAppOpensWS — asyncapi를 선언하면 app의 api/asyncapi.yaml을 읽어 ws 문이 열리고, 선언하지 않으면 읽지 않는다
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
	if undeclared := ParseAll(writeTree(t, files)).Apps["relay"]; undeclared.AsyncAPI != nil || undeclared.Opens(features.DoorWS) {
		t.Error("an undeclared contract must not be read")
	}
}
