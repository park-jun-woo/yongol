//ff:func feature=features type=test control=sequence
//ff:what decoder.mapping — 맵이 아니면 FTP-004, 빈 맵은 만들고 있는 맵에는 더하며, 받지 못한 키는 건너뛰고 키마다 위치를 적는다
package features

import "testing"

func TestDecoderMapping(t *testing.T) {
	var v struct {
		M map[string]CRUD `yaml:"m"`
		N map[string]CRUD `yaml:"n"`
	}
	d := decodeInto(t, "m: [1]\nn:\n  a: C\n  a: R\n  b: U\n", &v)
	expectDiags(t, d.diags, "FTP-004 1:4", "FTP-005 4:3")
	expectMessage(t, d.diags, 0, `m must be a mapping, got a list`)
	if v.M != nil || len(v.N) != 2 || v.N["a"] != "C" || v.N["b"] != "U" {
		t.Errorf("got %+v", v)
	}
	expectPos(t, d.src, "n.a", 3, 3)
	expectPos(t, d.src, "n.b", 5, 3)

	// an existing map is kept and added to
	w := map[string]CRUD{"keep": "R"}
	d = decodeInto(t, "add: D\n", &w)
	expectDiags(t, d.diags)
	if len(w) != 2 || w["keep"] != "R" || w["add"] != "D" {
		t.Errorf("got %v", w)
	}
}
