//ff:func feature=generate type=util control=iteration dimension=1
//ff:what generateHandlers — app 하나의 구독마다 internal/service/sub_<메서드>.go 처리기 파일을 쓴다
package generate

import (
	"path/filepath"
	"strings"
)

// generateHandlers writes one handler file per subscription of subs (one
// app's) into the service directory dir: the method the queue calls with
// each message, running the handle's flow from the app's flows (or
// failing without one). The file is sub_<method>.go, the method carrying
// the app prefix (subscribeData.Method).
func generateHandlers(dir, module string, flows map[string]flowRef, subs []subscribeData) error {
	for _, s := range subs {
		var flow *flowRef
		if f, ok := flows[s.Handle]; ok {
			flow = &f
		}
		data := handlerData{Module: module, Name: s.Method, Handle: s.Handle, Topic: s.Topic, Flow: flow}
		if err := renderTemplate("handler.go.tmpl", filepath.Join(dir, "sub_"+strings.ToLower(s.Method)+".go"), data); err != nil {
			return err
		}
	}
	return nil
}
