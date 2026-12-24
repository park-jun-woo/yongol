//ff:type feature=oatg type=model
//ff:what reject — op 문서의 거절 do 하나(op, code 숫자, code 위치)
package oatg

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// reject is one rejection do (tangstd errors Response) of an operation
// document whose code is a number literal, at that literal.
type reject struct {
	Op   *operation
	Code int
	Pos  diagnostic.Pos
}
