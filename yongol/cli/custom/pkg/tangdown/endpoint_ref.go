//ff:type feature=tangdown type=model
//ff:what endpointRef — op·처리기 문서의 업무 하나(문서, 문서 경로, 업무 위치)
package tangdown

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// endpointRef is the endpoint of an operation or handler document: the
// document, its path and the endpoint's position.
type endpointRef struct {
	Doc  *Document
	Path string
	Pos  diagnostic.Pos
}
