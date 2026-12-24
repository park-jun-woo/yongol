//ff:func feature=manifest type=test control=sequence
//ff:what nodeKind — 맵·목록은 종류 이름, 스칼라는 태그와 따옴표 친 값
package manifest

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestNodeKind(t *testing.T) {
	if got := nodeKind(&yaml.Node{Kind: yaml.MappingNode}); got != "a mapping" {
		t.Errorf("mapping: %q", got)
	}
	if got := nodeKind(&yaml.Node{Kind: yaml.SequenceNode}); got != "a list" {
		t.Errorf("sequence: %q", got)
	}
	if got := nodeKind(&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "a\"b"}); got != `!!str "a\"b"` {
		t.Errorf("scalar: %q", got)
	}
}
