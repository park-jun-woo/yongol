//ff:type feature=asyncapi type=model
//ff:what featureOp — features op 하나와 카탈로그 안 자리
package asyncapi

import "github.com/park-jun-woo/yongol/pkg/features"

// featureOp is one op of a features catalog with the key of its place
// ("features[0].ops[1]").
type featureOp struct {
	features.Op
	At string
}
