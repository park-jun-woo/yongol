//ff:type feature=ftoa type=model
//ff:what input — 규칙이 읽는 두 SSOT를 펼친 것(features op, OpenAPI operation)
package ftoa

// input is what the rules read: the ops of the features catalog in
// catalog order and the operations of the app's OpenAPI document in
// app, route and method order.
type input struct {
	Ops        []featureOp
	Unrouted   map[string]bool // ops the catalog has without an HTTP path
	Operations []operation
}
