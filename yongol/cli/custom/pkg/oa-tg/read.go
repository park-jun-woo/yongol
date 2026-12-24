//ff:type feature=oatg type=model
//ff:what read — op 문서가 읽는 request·query 경로 하나(op, 루트, 둘째 단계, 위치)
package oatg

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// read is one context path 맥락[Root][Name] an operation document reads,
// Root being request or query, at the path in the TANGDOWN document.
type read struct {
	Op   *operation
	Root string
	Name string
	Pos  diagnostic.Pos
}
