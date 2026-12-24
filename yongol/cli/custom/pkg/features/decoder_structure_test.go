//ff:func feature=features type=test control=sequence
//ff:what decoder.structure — 맵이 아니면 FTP-004, 받지 못한 키는 건너뛰고, 모르는 키는 아는 키 목록과 함께 FTP-003, 아는 키는 필드에 읽는다
package features

import "testing"

func TestDecoderStructure(t *testing.T) {
	type inner struct {
		A string `yaml:"a"`
		B bool   `yaml:"b"`
		c string
	}
	var v struct {
		In  inner `yaml:"in"`
		Bad inner `yaml:"bad"`
	}
	d := decodeInto(t, "in:\n  a: x\n  a: y\n  zz: 1\n  b: true\nbad: 3\n", &v)
	expectDiags(t, d.diags, "FTP-005 3:3", "FTP-003 4:3", "FTP-004 6:6")
	expectMessage(t, d.diags, 1, `unknown key "zz" in in; known keys: a, b`)
	expectMessage(t, d.diags, 2, `bad must be a mapping, got !!int "3"`)
	if v.In.A != "x" || !v.In.B || v.In.c != "" || v.Bad != (inner{}) {
		t.Errorf("got %+v", v)
	}
	expectPos(t, d.src, "in.b", 5, 3)
}
