//ff:type feature=tangdown type=model
//ff:what codecs — 표면 언어(manifest backend.tangdown 값) → tangdown codec. ko는 codec/ko, en은 codec/en
package tangdown

import (
	"github.com/tangine/tangcore/go/pkg/codec/en"
	"github.com/tangine/tangcore/go/pkg/codec/ko"
)

// codecs maps each TANGDOWN surface language yongol reads (the values of
// manifest.yaml backend.tangdown) to the tangdown codec that parses it.
var codecs = map[string]encoder{
	"ko": ko.KoCodec{},
	"en": en.ENCodec{},
}
