//ff:func feature=generate type=util control=iteration dimension=1
//ff:what clientFor — 클라이언트 app의 받는 오퍼레이션마다 그것을 실행하는 service 메서드
package generate

func clientFor(a backendApp) clientData {
	d := clientData{Pkg: a.Pkg}
	for _, op := range a.App.AsyncAPI.Receives() {
		d.Receives = append(d.Receives, wsReceive{Name: op.Key, Method: "Receive_" + a.Pkg + "_" + op.Key})
	}
	return d
}
