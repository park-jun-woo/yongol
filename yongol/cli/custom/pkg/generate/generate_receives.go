//ff:func feature=generate type=generator control=iteration dimension=2
//ff:what generateReceives — internal/service의 메시지 업무(ws·wss 서버와 클라이언트): 맥락·답·거절 도우미 receive.go와 receive 오퍼레이션마다 다리 메서드 파일
package generate

import (
	"path/filepath"

	"github.com/tangine/tangcore/go/pkg/gen"
)

// generateReceives writes into internal/service, beside what
// generateService writes, the bridge of the WebSocket servers and clients: receive.go
// (the TANGDOWN context of a message, its answer and its refusal) once,
// and one file per receive operation with its method
// Receive_<app package>_<operation>. An operation that is also an HTTP
// operation runs the same flow from both methods. Without
// messages nothing is written. The file name ends in _ws because Go reads
// endings such as _test and _windows as build constraints, and keeps the
// case of the operation so that Ping and PING are two files.
func generateReceives(backend, module string, apps []backendApp) error {
	apps = messageApps(apps)
	if len(apps) == 0 {
		return nil
	}
	dir := filepath.Join(backend, "internal", "service")
	if err := renderTemplate("receive.go.tmpl", filepath.Join(dir, "receive.go"), struct{ Module string }{module}); err != nil {
		return err
	}
	for _, a := range apps {
		for _, op := range a.App.AsyncAPI.Receives() {
			data := receiveData{Module: module, App: a.Pkg, Name: op.Key, Reply: op.Reply != nil}
			if f, ok := a.Flows[gen.GoIdentExported(op.Key)]; ok {
				data.Flow = &f
			}
			if err := renderTemplate("receive_op.go.tmpl", filepath.Join(dir, "receive_"+a.Pkg+"_"+op.Key+"_ws.go"), data); err != nil {
				return err
			}
		}
	}
	return nil
}
