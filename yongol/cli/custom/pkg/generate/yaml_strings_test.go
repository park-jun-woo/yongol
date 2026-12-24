//ff:func feature=generate type=test control=iteration dimension=1
//ff:what yamlStrings 시험 — 문자열 하나, 목록(문자열 아닌 항목은 뺌), 없는 값
package generate

import (
	"slices"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestYAMLStrings(t *testing.T) {
	cases := map[string][]string{
		"v: .":                {"."},
		"v: [models/a, b]":    {"models/a", "b"},
		"v: [a, {k: x}, [y]]": {"a"},
		"w: 1":                nil,
	}
	for src, want := range cases {
		var doc struct {
			V yaml.Node `yaml:"v"`
		}
		if err := yaml.Unmarshal([]byte(src), &doc); err != nil {
			t.Fatal(err)
		}
		if got := yamlStrings(doc.V); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", src, got, want)
		}
	}
}
