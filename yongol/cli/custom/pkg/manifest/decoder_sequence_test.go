//ff:func feature=manifest type=test control=sequence
//ff:what decoder.sequence — 목록이 아니면 MFP-004, 목록은 항목마다 path[i] 위치를 적고 값을 읽는다
package manifest

import "testing"

func TestDecoderSequence(t *testing.T) {
	var v struct {
		L []string `yaml:"l"`
		E []string `yaml:"e"`
		X []string `yaml:"x"`
	}
	d := decodeInto(t, "l:\n  - a\n  - b\ne: []\nx: {k: v}\n", &v)
	expectDiags(t, d.diags, "MFP-004 5:4")
	expectMessage(t, d.diags, 0, `x must be a list, got a mapping`)
	if len(v.L) != 2 || v.L[0] != "a" || v.L[1] != "b" || v.E == nil || len(v.E) != 0 || v.X != nil {
		t.Errorf("got %+v", v)
	}
	expectPos(t, d.src, "l[0]", 2, 5)
	expectPos(t, d.src, "l[1]", 3, 5)
}
