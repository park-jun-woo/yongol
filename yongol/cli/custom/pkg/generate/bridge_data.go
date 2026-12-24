//ff:type feature=generate type=model
//ff:what bridgeData — op 다리 템플릿(op.go.tmpl)에 넣는 값
package generate

// bridgeData fills templates/op.go.tmpl for one operation: the import path
// of its app's oapi-codegen package (imported as api), its flow (nil when
// no operation document exists), the success response it answers with
// (nil when none is declared) and the error responses by status.
type bridgeData struct {
	Module  string
	API     string
	Name    string
	Flow    *flowRef
	Success *apiResponse
	Errors  []apiResponse
}
