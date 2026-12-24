//ff:func feature=manifest type=test control=sequence
//ff:what decoder.typeError — 노드 위치에 "경로 must be 기대, got 실제" MFP-004를 낸다(최상위는 the document)
package manifest

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestDecoderTypeError(t *testing.T) {
	d := &decoder{src: &Source{File: "x.yaml"}}
	d.typeError(&yaml.Node{Kind: yaml.SequenceNode, Line: 1, Column: 1}, "", "a mapping")
	d.typeError(&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "yes", Line: 3, Column: 7}, "backend.lang", "a string")
	expectDiags(t, d.diags, "MFP-004 1:1", "MFP-004 3:7")
	expectMessage(t, d.diags, 0, `the document must be a mapping, got a list`)
	expectMessage(t, d.diags, 1, `backend.lang must be a string, got !!bool "yes"`)
}
