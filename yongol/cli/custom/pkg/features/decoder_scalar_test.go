//ff:func feature=features type=test control=sequence
//ff:what decoder.scalar — 문자열·불 필드를 태그에 맞게 읽고, 태그가 틀리면 FTP-004, 스키마에 없는 Go 종류(int)도 FTP-004
package features

import "testing"

func TestDecoderScalar(t *testing.T) {
	var v struct {
		S  string `yaml:"s"`
		B  bool   `yaml:"b"`
		I  int    `yaml:"i"`
		S2 string `yaml:"s2"`
		B2 bool   `yaml:"b2"`
		C  CRUD   `yaml:"c"`
	}
	d := decodeInto(t, "s: hi\nb: true\ni: 3\ns2: 5\nb2: yes\nc: CR\n", &v)
	expectDiags(t, d.diags, "FTP-004 3:4", "FTP-004 4:5", "FTP-004 5:5")
	expectMessage(t, d.diags, 0, `i must be a value of Go kind int, got !!int "3"`)
	expectMessage(t, d.diags, 1, `s2 must be a string, got !!int "5"`)
	expectMessage(t, d.diags, 2, `b2 must be a boolean (true or false), got !!str "yes"`)
	if v.S != "hi" || !v.B || v.I != 0 || v.S2 != "" || v.B2 || v.C != "CR" {
		t.Errorf("got %+v", v)
	}
}
