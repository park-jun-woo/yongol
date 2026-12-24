//ff:func feature=orchestrator type=test control=iteration dimension=1
//ff:what addServeHost 시험 — 명령 옆에 실제 서버가 있을 때만(openapi 선언, asyncapi 문서가 서버이거나 깨짐) Custom에 yongol/serve가 든다
package yongol

import (
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/custom"
)

func TestAddServeHost(t *testing.T) {
	const (
		head   = "asyncapi: 3.1.0\ninfo: {title: T, version: \"1\"}\n"
		client = head + "servers:\n  events: {host: 'broker:9092', protocol: kafka}\n"
		server = head + `servers:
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
	)
	for _, tc := range []struct {
		name, controller string
		files            map[string]string
		want             bool
	}{
		{"openapi", "[opencli, openapi]", nil, true},
		{"server document", "[opencli, asyncapi]", map[string]string{"relay/api/asyncapi.yaml": server}, true},
		{"broken document", "[opencli, asyncapi]", map[string]string{"relay/api/asyncapi.yaml": head}, true},
		{"client document", "[opencli, asyncapi]", map[string]string{"relay/api/asyncapi.yaml": client}, false},
		{"client and server", "[opencli, asyncapi]", map[string]string{"relay/api/asyncapi.yaml": server, "bill/api/asyncapi.yaml": client}, true},
		{"client beside openapi", "[opencli, openapi, asyncapi]", map[string]string{"relay/api/asyncapi.yaml": client}, true},
		{"no document", "[opencli, asyncapi]", nil, false},
		{"no command", "[openapi, asyncapi]", map[string]string{"relay/api/asyncapi.yaml": server}, false},
		{"commands alone", "opencli", nil, false},
	} {
		files := withFiles(tc.files)
		files["manifest.yaml"] = strings.Replace(backendManifest, "backend:", "backend:\n  controller: "+tc.controller, 1) + offFrontend
		fs := ParseAll(writeTree(t, files))
		got := slices.ContainsFunc(fs.Custom, func(p custom.Package) bool { return p.Path == tangdown.PathServe })
		if got != tc.want {
			t.Errorf("%s: yongol/serve %v, want %v (%v)", tc.name, got, tc.want, fs.ParseDiagnostics)
		}
	}
}
