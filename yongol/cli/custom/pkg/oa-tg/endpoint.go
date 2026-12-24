//ff:type feature=oatg type=model
//ff:what endpoint — operation 이름의 업무 하나(op, 문서 폴더, 업무 이름 위치)
package oatg

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// endpoint is one tangdown:업무 endpoint named after an operationId: its
// operation, the folder of its document (the TANGDOWN package whose cases it
// shares) and the position of its name.
type endpoint struct {
	Op  *operation
	Dir string
	Pos diagnostic.Pos
}
