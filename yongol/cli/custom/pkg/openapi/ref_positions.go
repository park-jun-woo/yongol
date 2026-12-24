//ff:func feature=openapi type=parser control=sequence
//ff:what refPositions — 원문에서 값이 ref인 "$ref" 키의 위치를 모두 찾는다
package openapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// refPositions returns the position of every "$ref" key whose value is
// ref, in source order. A file that is not valid YAML gives none.
func refPositions(path string, data []byte, ref string) []diagnostic.Pos {
	root := yamlRoot(data)
	if root == nil {
		return nil
	}
	var out []diagnostic.Pos
	collectRefs(path, root, ref, &out)
	return out
}
