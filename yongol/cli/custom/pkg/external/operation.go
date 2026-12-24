//ff:type feature=external type=model
//ff:what operation — 생성할 do 하나: OpenAPI operation 하나의 Go 이름·파일·메서드·경로·입력·출력 타입
package external

// operation is one OpenAPI operation as a generated do: its Go function
// Name, its File in the package, the operationId, the HTTP Method and Path
// template, the Summary (one line), its inputs (Params, in Usage order) and
// the Usage type of the output result ("" when the operation has no 2xx
// JSON answer) and the Usage text of its Funcs entry.
type operation struct {
	Name    string
	File    string
	ID      string
	Method  string
	Path    string
	Summary string
	Params  []param
	Out     string
	Usage   string
}
