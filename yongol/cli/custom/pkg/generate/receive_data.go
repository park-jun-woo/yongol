//ff:type feature=generate type=model
//ff:what receiveData — ws 업무 다리 템플릿(receive_op.go.tmpl)에 넣는 값
package generate

// receiveData fills templates/receive_op.go.tmpl for one receive
// operation: the Go package name of its app, its name, whether it has a
// reply and its flow (nil when no operation document exists).
type receiveData struct {
	Module string
	App    string
	Name   string
	Reply  bool
	Flow   *flowRef
}
