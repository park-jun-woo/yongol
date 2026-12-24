//ff:func feature=openapi type=test control=sequence
//ff:what yamlRoot — 잘못된 YAML·빈 원문은 nil, 아니면 첫 문서의 최상위 노드
package openapi

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestYamlRoot(t *testing.T) {
	if yamlRoot([]byte("a: [\n")) != nil {
		t.Error("invalid yaml must give nil")
	}
	if yamlRoot(nil) != nil {
		t.Error("empty input must give nil")
	}
	n := yamlRoot([]byte("a: 1\n"))
	if n == nil || n.Kind != yaml.MappingNode || n.Content[0].Value != "a" {
		t.Errorf("got %+v", n)
	}
}
