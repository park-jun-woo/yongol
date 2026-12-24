//ff:func feature=asyncapi type=rule control=selection
//ff:what listenerIssue — 서버의 protocol(ws·wss)과 manifest backend.ws·tls의 어긋남 하나
package asyncapi

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func listenerIssue(s Server, ws *manifest.WS) (diagnostic.Diagnostic, bool) {
	switch {
	case ws == nil:
		return crossIssue(s.Pos, CodeListener, "", "this document declares a WebSocket server, but manifest.yaml has no backend.ws", "Write backend.ws with its port"), true
	case s.Protocol == "wss" && ws.TLS == nil:
		return crossIssue(s.ProtocolPos, CodeListener, "", "protocol is wss, but manifest.yaml has no backend.ws.tls", "Write backend.ws.tls, or protocol: ws"), true
	case s.Protocol == "ws" && ws.TLS != nil:
		return crossIssue(s.ProtocolPos, CodeListener, "", "protocol is ws, but manifest.yaml has backend.ws.tls: the server speaks wss only", "Write protocol: wss, or drop backend.ws.tls"), true
	}
	return diagnostic.Diagnostic{}, false
}
