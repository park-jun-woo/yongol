//ff:type feature=generate type=model
//ff:what rateData — manifest rate_limit 항목 하나(op, 횟수, 기간 Go 식)
package generate

// rateData is one manifest backend.rate_limit entry: the operationId, the
// requests allowed and the period as a Go expression.
type rateData struct {
	Op     string
	Rate   int
	Period string
}
