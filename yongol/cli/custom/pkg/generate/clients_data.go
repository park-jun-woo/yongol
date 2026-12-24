//ff:type feature=generate type=model
//ff:what clientsData — internal/service/clients.go의 값(모듈, 클라이언트 app과 받는 오퍼레이션)
package generate

// clientsData fills templates/clients.go.tmpl.
type clientsData struct {
	Module string
	Apps   []clientData
}
