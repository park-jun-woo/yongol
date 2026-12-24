//ff:func feature=asyncapi type=parser control=sequence
//ff:what reader.pos — 노드의 파일:줄:열(yaml.v3의 문자 열을 바이트 열로). nil이면 파일만
package asyncapi

import (
	"github.com/tangine/tangstd/go/pkg/diagnostic"
	"gopkg.in/yaml.v3"
)

func (r *reader) pos(n *yaml.Node) diagnostic.Pos {
	if n == nil {
		return diagnostic.Pos{File: r.file}
	}
	return diagnostic.Pos{File: r.file, Line: n.Line, Col: diagnostic.ByteCol(r.data, n.Line, n.Column)}
}
