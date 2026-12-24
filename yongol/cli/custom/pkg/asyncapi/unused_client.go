//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what unusedClient — 클라이언트 계약인데 어느 업무도 yongol/async로 쓰지 않는 채널(AAV-003). 서버를 열려다 asyncapi 선언을 빠뜨린 문서도 여기서 걸린다
package asyncapi

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// unusedClient finds the channels of the client document doc that no flow
// puts to use; execs are the yongol/async statements of the app. The role
// of a ws or wss document rests on what manifest.yaml does not say, so a
// server whose asyncapi was forgotten must not pass for a client.
func unusedClient(doc *Document, execs []tangdown.OpExec) []diagnostic.Diagnostic {
	if !doc.IsSocketClient() {
		return nil
	}
	var out []diagnostic.Diagnostic
	for _, ch := range doc.Channels {
		if !doc.puts(ch, execs) {
			out = append(out, crossIssue(ch.AddressPos, CodeServer, "", fmt.Sprintf("backend.controller does not declare asyncapi, so this app is a client of %s, but no flow hands over the messages of %s", doc.Servers[0].Host, ch.Address), fmt.Sprintf("If this app is the server, declare asyncapi in backend.controller and write backend.ws in manifest.yaml; if it is a client, call Frames of yongol/async with address: %q and give receive and send to the code that holds the connection", ch.Address)))
		}
	}
	return out
}
