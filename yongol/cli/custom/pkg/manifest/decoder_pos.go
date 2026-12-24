//ff:func feature=manifest type=parser control=sequence
//ff:what decoder.pos — 노드의 파일:줄:열(yaml.v3의 문자 열을 바이트 열로)
package manifest

import (
	"gopkg.in/yaml.v3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// pos is the position of node n in the source file. yaml.v3 counts the
// column in characters; Pos counts bytes.
func (d *decoder) pos(n *yaml.Node) diagnostic.Pos {
	return diagnostic.Pos{File: d.src.File, Line: n.Line, Col: diagnostic.ByteCol(d.data, n.Line, n.Column)}
}
