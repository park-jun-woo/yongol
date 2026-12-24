//ff:func feature=cli type=util control=iteration dimension=1
//ff:what appMessages — app 이름 → AsyncAPI 서버 문서(ws·wss). 바깥 서버의 클라이언트 문서와 문서 없는 app은 뺀다
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/asyncapi"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// appMessages maps every app whose AsyncAPI document declares a WebSocket
// server of this project to that document.
func appMessages(fs *yongol.Fullstack) map[string]*asyncapi.Document {
	out := map[string]*asyncapi.Document{}
	for name, a := range fs.Apps {
		if a != nil && a.AsyncAPI != nil && a.AsyncAPI.IsServer() {
			out[name] = a.AsyncAPI
		}
	}
	return out
}
