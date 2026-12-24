//ff:type feature=tangdown type=model
//ff:what encoder — tangdown 표면 언어 codec(codec/ko, codec/en)의 공통 Encode
package tangdown

import "github.com/tangine/tangcore/go/pkg/tangeul/doc"

// encoder is what yongol uses of a tangdown surface codec: ko.KoCodec and
// en.ENCodec both encode a markdown source into a tiled doc.Doc.
type encoder interface {
	Encode(src []byte, path string) (*doc.Doc, error)
}
