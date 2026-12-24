//ff:func feature=manifest type=test control=sequence
//ff:what decoder.scalar — 문자열·불·정수·실수 필드를 태그에 맞게 읽고, 태그가 틀리면 MFP-004, 스키마에 없는 Go 종류(uint)도 MFP-004
package manifest

import "testing"

func TestDecoderScalar(t *testing.T) {
	var v struct {
		S  string  `yaml:"s"`
		B  bool    `yaml:"b"`
		I  int     `yaml:"i"`
		U  uint    `yaml:"u"`
		F  float64 `yaml:"f"`
		G  float64 `yaml:"g"`
		S2 string  `yaml:"s2"`
	}
	d := decodeInto(t, "s: hi\nb: true\ni: 3\nu: 1\nf: 2\ng: 2.5\ns2: 5\n", &v)
	expectDiags(t, d.diags, "MFP-004 4:4", "MFP-004 7:5")
	expectMessage(t, d.diags, 0, `u must be a value of Go kind uint, got !!int "1"`)
	expectMessage(t, d.diags, 1, `s2 must be a string, got !!int "5"`)
	if v.S != "hi" || !v.B || v.I != 3 || v.U != 0 || v.F != 2 || v.G != 2.5 || v.S2 != "" {
		t.Errorf("got %+v", v)
	}
}
