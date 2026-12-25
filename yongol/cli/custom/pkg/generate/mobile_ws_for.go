//ff:func feature=generate type=parser control=iteration dimension=1
//ff:what mobileWSFor — wss 문서의 오퍼레이션을 원문 순서로 모바일 관점의 메시지로 만든다. 서버 문서면 방향을 뒤집고 route_prefix를 붙이며, 클라이언트 문서면 그대로 둔다
package generate

import (
	"github.com/park-jun-woo/yongol/pkg/asyncapi"
)

// mobileWSFor reads the operations of doc in file order. A server document
// speaks for the server: what it receives the app sends, on the path the
// server listens on (wsChannelFor). A client document already speaks for
// the app and its address is the path of the outside server.
func mobileWSFor(doc *asyncapi.Document, prefix string) ([]mobileWS, error) {
	if !doc.HasMessages() || len(doc.Servers) != 1 {
		return nil, mobileRefused(doc.Pos, "an AsyncAPI document of another broker is not supported; mobile apps connect to wss only")
	}
	server := doc.Servers[0]
	if server.Protocol != "wss" {
		return nil, mobileRefused(server.ProtocolPos, "the protocol %s is not supported; mobile apps connect to wss only", server.Protocol)
	}
	auth, err := mobileWSAuth(server)
	if err != nil {
		return nil, err
	}
	actions := map[string]string{"send": "send", "receive": "receive"}
	if doc.IsServer() {
		actions = map[string]string{"send": "receive", "receive": "send"}
	} else {
		prefix = ""
	}
	var out []mobileWS
	for _, op := range doc.Operations {
		m := op.Message()
		if op.Channel == nil || m == nil {
			return nil, mobileRefused(op.Pos, "the operation %s has no channel or no message", op.Key)
		}
		w := mobileWS{ID: op.Key, Path: prefix + op.Channel.Address, Action: actions[op.Action], Message: m.Key, Auth: auth}
		if r := op.ReplyMessage(); r != nil {
			w.Reply = r.Key
		}
		out = append(out, w)
	}
	return out, nil
}
