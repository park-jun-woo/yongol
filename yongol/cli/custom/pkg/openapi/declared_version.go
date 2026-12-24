//ff:func feature=openapi type=parser control=sequence
//ff:what declaredVersion — kin-openapi 적재 전에 원문 최상위 openapi 값과 위치를 읽는다(YAML로 못 읽으면 ok=false)
package openapi

import (
	"gopkg.in/yaml.v3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// declaredVersion reads the top-level `openapi:` value from the source,
// before kin-openapi loads it, and the position to report it at: the value
// when present, otherwise the document's first key (the file when it is
// empty). A missing or non-scalar value reads as "". ok is false when
// data is not YAML; the loader then reports the syntax error.
func declaredVersion(path string, data []byte) (version string, at diagnostic.Pos, ok bool) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return "", diagnostic.Pos{}, false
	}
	at = diagnostic.Pos{File: path}
	if len(doc.Content) == 0 {
		return "", at, true
	}
	root := doc.Content[0]
	at.Line, at.Col = root.Line, root.Column
	if root.Kind != yaml.MappingNode {
		return "", at, true
	}
	if _, v := mappingEntry(root, "openapi"); v != nil && v.Kind == yaml.ScalarNode {
		return v.Value, diagnostic.Pos{File: path, Line: v.Line, Col: v.Column}, true
	}
	return "", at, true
}
