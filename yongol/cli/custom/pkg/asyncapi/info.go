//ff:type feature=asyncapi type=model
//ff:what Info — 문서의 info(제목, 판, 설명)
package asyncapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Info is the info object.
type Info struct {
	Title       string
	Version     string
	Description string
	Pos         diagnostic.Pos // the info key
}
