//ff:func feature=manifest type=test control=sequence
//ff:what decoder.mapping — 맵이 아니면 MFP-004, 빈 맵은 만들고 있는 맵에는 더하며, 받지 못한 키는 건너뛰고 키마다 위치를 적는다
package manifest

import "testing"

func TestDecoderMapping(t *testing.T) {
	var v struct {
		M map[string]int `yaml:"m"`
		N map[string]int `yaml:"n"`
	}
	d := decodeInto(t, "m: [1]\nn:\n  a: 1\n  a: 2\n  b: 3\n", &v)
	expectDiags(t, d.diags, "MFP-004 1:4", "MFP-005 4:3")
	expectMessage(t, d.diags, 0, `m must be a mapping, got a list`)
	if v.M != nil || len(v.N) != 2 || v.N["a"] != 1 || v.N["b"] != 3 {
		t.Errorf("got %+v", v)
	}
	expectPos(t, d.src, "n.a", 3, 3)
	expectPos(t, d.src, "n.b", 5, 3)

	// an existing map is kept and added to
	w := map[string]int{"keep": 7}
	d = decodeInto(t, "add: 8\n", &w)
	expectDiags(t, d.diags)
	if len(w) != 2 || w["keep"] != 7 || w["add"] != 8 {
		t.Errorf("got %v", w)
	}
}
