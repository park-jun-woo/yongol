//ff:func feature=features type=test control=sequence
//ff:what decoder.value — 별칭을 풀고, null은 영값(포인터는 nil)으로 두고, 상태 맵·포인터·구조체·맵·목록·스칼라로 나눠 읽는다
package features

import "testing"

func TestDecoderValue(t *testing.T) {
	var v struct {
		N map[string]CRUD `yaml:"n"`
		S struct {
			A string `yaml:"a"`
		} `yaml:"s"`
		M  map[string]CRUD `yaml:"m"`
		L  []string        `yaml:"l"`
		X  string          `yaml:"x"`
		AX string          `yaml:"ax"`
		ST []State         `yaml:"st"`
		PF *bool           `yaml:"pf"`
		PN *bool           `yaml:"pn"`
		PM *bool           `yaml:"pm"`
	}
	d := decodeInto(t, "n: ~\ns: {a: b}\nm: {posts: CR}\nl: [x]\nx: &a hi\nax: *a\nst: {a: [b], b: []}\npf: false\npn: ~\n", &v)
	expectDiags(t, d.diags)
	if v.N != nil || v.S.A != "b" || v.M["posts"] != "CR" || len(v.L) != 1 || v.L[0] != "x" || v.X != "hi" || v.AX != "hi" {
		t.Errorf("got %+v", v)
	}
	if len(v.ST) != 2 || v.ST[0].Name != "a" || v.ST[0].Next[0] != "b" || v.ST[1].Name != "b" {
		t.Errorf("states: %+v", v.ST)
	}
	if v.PF == nil || *v.PF || v.PN != nil || v.PM != nil {
		t.Errorf("pointers: pf %v, pn %v, pm %v", v.PF, v.PN, v.PM)
	}
	var bad struct {
		P *bool `yaml:"p"`
	}
	d = decodeInto(t, "p: yes\n", &bad)
	expectDiags(t, d.diags, "FTP-004 1:4")
}
