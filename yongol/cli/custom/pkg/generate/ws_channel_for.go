//ff:func feature=generate type=util control=iteration dimension=1
//ff:what wsChannelFor — 채널 하나의 접속 경로와 오퍼레이션(원문 순서, 받는 것은 service 메서드와 함께)
package generate

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/asyncapi"
)

// wsChannelFor reads the channel ch of the app a. Its path is what
// asyncapi.CheckApps compares: the route prefix, then the address.
func wsChannelFor(a backendApp, ch *asyncapi.Channel) wsChannel {
	c := wsChannel{Address: ch.Address, Path: strings.TrimSuffix(a.Eff.RoutePrefix, "/") + ch.Address}
	var names []string
	for _, op := range a.App.AsyncAPI.Operations {
		if op.Channel != ch {
			continue
		}
		names = append(names, op.Key)
		if op.Action == "receive" {
			c.Receives = append(c.Receives, wsReceive{Name: op.Key, Method: "Receive_" + a.Pkg + "_" + op.Key})
		}
	}
	c.Operations = fmt.Sprintf("%#v", names)
	return c
}
