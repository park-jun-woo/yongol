//ff:func feature=manifest type=test-helper control=sequence
//ff:what decodeInto — YAML 문서를 decoder.value로 임의의 Go 값(포인터)에 읽고 decoder를 돌려준다
package manifest

import (
	"reflect"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// decodeInto decodes the single YAML document src into *ptr with a fresh
// decoder (file x.yaml) and returns the decoder for its diagnostics and
// recorded positions.
func decodeInto(t *testing.T, src string, ptr any) *decoder {
	t.Helper()
	var n yaml.Node
	if err := yaml.Unmarshal([]byte(src), &n); err != nil {
		t.Fatal(err)
	}
	d := &decoder{src: &Source{File: "x.yaml", Positions: map[string]diagnostic.Pos{}}}
	d.value(n.Content[0], "", reflect.ValueOf(ptr).Elem())
	return d
}
