//ff:type feature=asyncapi type=parser
//ff:what reader — 문서 하나를 읽는 동안의 상태(원문, 최상위 노드, 만드는 중인 모델, 진단)
package asyncapi

import (
	"github.com/tangine/tangstd/go/pkg/diagnostic"
	"gopkg.in/yaml.v3"
)

type reader struct {
	file     string
	data     []byte
	dials    bool // a ws or wss server is one the app connects to (ParseClientFile)
	root     *yaml.Node
	doc      *Document
	messages map[string]*Message // components.messages of a ws or wss document
	inline   []*Message          // messages written inside a channel
	diags    []diagnostic.Diagnostic
}
