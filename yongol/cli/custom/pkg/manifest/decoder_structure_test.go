//ff:func feature=manifest type=test control=sequence
//ff:what decoder.structure — 맵이 아니면 MFP-004, 받지 못한 키는 건너뛰고, 모르는 키는 아는 키 목록과 함께 MFP-003, 아는 키는 필드에 읽는다
package manifest

import "testing"

func TestDecoderStructure(t *testing.T) {
	type inner struct {
		A string `yaml:"a"`
		B int    `yaml:"b"`
		c string
	}
	var v struct {
		In  inner `yaml:"in"`
		Bad inner `yaml:"bad"`
	}
	d := decodeInto(t, "in:\n  a: x\n  a: y\n  zz: 1\n  b: 2\nbad: 3\n", &v)
	expectDiags(t, d.diags, "MFP-005 3:3", "MFP-003 4:3", "MFP-004 6:6")
	expectMessage(t, d.diags, 1, `unknown key "zz" in in; known keys: a, b`)
	expectMessage(t, d.diags, 2, `bad must be a mapping, got !!int "3"`)
	if v.In.A != "x" || v.In.B != 2 || v.In.c != "" || v.Bad != (inner{}) {
		t.Errorf("got %+v", v)
	}
	expectPos(t, d.src, "in.b", 5, 3)
}
