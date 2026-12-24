//ff:type feature=ftoa type=model
//ff:what featureOp — features op 하나(operationId, public, op 키와 public 키의 위치)
package ftoa

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// featureOp is one op of the features catalog, flattened with the
// positions the rules report: At is its op key, PublicAt its public key
// (the op when public is not written).
type featureOp struct {
	ID       string
	Public   bool
	At       diagnostic.Pos
	PublicAt diagnostic.Pos
}
