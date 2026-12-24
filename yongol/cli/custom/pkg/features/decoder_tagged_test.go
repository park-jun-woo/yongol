//ff:func feature=features type=test control=sequence
//ff:what decoder.tagged — 태그가 맞으면 yaml.v3로 읽고, 맞지 않으면 FTP-004(불 자리의 "yes"·문자열, 문자열 자리의 수)
package features

import "testing"

func TestDecoderTagged(t *testing.T) {
	_, diags := Parse("features.yaml", []byte("features:\n  - ops:\n      - public: yes\n"))
	expectDiags(t, diags, "FTP-004 3:17")
	expectMessage(t, diags, 0, `features[0].ops[0].public must be a boolean (true or false), got !!str "yes"`)

	_, diags = Parse("features.yaml", []byte("features:\n  - ops:\n      - op: 12\n"))
	expectDiags(t, diags, "FTP-004 3:13")
	expectMessage(t, diags, 0, `features[0].ops[0].op must be a string, got !!int "12"`)

	doc := mustParse(t, "features:\n  - ops:\n      - op: \"12\"\n        public: true\n")
	if op := doc.Features[0].Ops[0]; op.OperationID != "12" || !op.Public {
		t.Errorf("got %+v", op)
	}

	// a tag that matches but cannot be decoded (an explicit !!bool on a word) is reported with the yaml.v3 error
	var v struct {
		B bool `yaml:"b"`
	}
	d := decodeInto(t, "b: !!bool hello\n", &v)
	expectDiags(t, d.diags, "FTP-004 1:4")
	expectMessage(t, d.diags, 0, "b: yaml: ")
}
