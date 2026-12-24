//ff:func feature=openapi type=parser control=iteration dimension=1
//ff:what collectRefs — 노드 아래에서 값이 ref인 "$ref" 키의 위치를 모은다
package openapi

import (
	"gopkg.in/yaml.v3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// collectRefs appends to out the position of every "$ref" key under n
// whose scalar value is ref, depth first in source order. Col is yaml's
// character column; Parse converts it to bytes.
func collectRefs(path string, n *yaml.Node, ref string, out *[]diagnostic.Pos) {
	for i, c := range n.Content {
		if isRefKey(n, i, ref) {
			*out = append(*out, diagnostic.Pos{File: path, Line: c.Line, Col: c.Column})
		}
		collectRefs(path, c, ref, out)
	}
}
