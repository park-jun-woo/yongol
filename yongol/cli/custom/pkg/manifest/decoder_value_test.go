//ff:func feature=manifest type=test control=sequence
//ff:what decoder.value — 별칭을 풀고, null은 영값으로 두고, TextUnmarshaler·포인터·구조체·맵·목록·스칼라로 나눠 읽는다
package manifest

import (
	"testing"
)

func TestDecoderValue(t *testing.T) {
	var v struct {
		C Claim `yaml:"c"`
		P *int  `yaml:"p"`
		N *int  `yaml:"n"`
		S struct {
			A string `yaml:"a"`
		} `yaml:"s"`
		M  map[string]int `yaml:"m"`
		L  []int          `yaml:"l"`
		X  string         `yaml:"x"`
		AX string         `yaml:"ax"`
	}
	d := decodeInto(t, "c: id:int64\np: 4\nn: ~\ns: {a: b}\nm: {k: 1}\nl: [2]\nx: &a hi\nax: *a\n", &v)
	expectDiags(t, d.diags)
	if v.C != (Claim{Key: "id", Type: "int64"}) || v.P == nil || *v.P != 4 || v.N != nil {
		t.Errorf("got %+v", v)
	}
	if v.S.A != "b" || v.M["k"] != 1 || len(v.L) != 1 || v.L[0] != 2 || v.X != "hi" || v.AX != "hi" {
		t.Errorf("got %+v", v)
	}
}
