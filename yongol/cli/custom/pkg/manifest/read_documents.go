//ff:func feature=manifest type=parser control=iteration dimension=1
//ff:what readDocuments — YAML 문서를 모두 읽어 첫 문서의 내용 노드를 돌려준다. 문법 오류·둘째 문서는 진단
package manifest

import (
	"bytes"
	"errors"
	"io"

	"gopkg.in/yaml.v3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// readDocuments decodes every YAML document in data. It returns the content
// node of the first one (nil for an empty file or a syntax error) and a
// diagnostic for a syntax error or for each further document.
func readDocuments(path string, data []byte) (*yaml.Node, []diagnostic.Diagnostic) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var root *yaml.Node
	var diags []diagnostic.Diagnostic
	for {
		var n yaml.Node
		err := dec.Decode(&n)
		if errors.Is(err, io.EOF) {
			return root, diags
		}
		if err != nil {
			return nil, append(diags, syntaxDiagnostic(path, err))
		}
		if root != nil {
			diags = append(diags, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path, Line: n.Line, Col: diagnostic.ByteCol(data, n.Line, n.Column)}, Code: CodeMultiDoc, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Message: "manifest.yaml must hold one YAML document; this one would be ignored"})
			continue
		}
		root = n.Content[0]
	}
}
