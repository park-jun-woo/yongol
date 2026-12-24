//ff:func feature=manifest type=test control=sequence
//ff:what decoder.listed — list 태그가 있는 문자열 키만 목록을 받고 항목 위치를 적는다. 별칭 목록도 읽고, 다른 형은 그대로 MFP-004
package manifest

import "testing"

func TestDecoderListed(t *testing.T) {
	type twin struct {
		One  string   `yaml:"one" list:"Many"`
		Many []string `yaml:"-"`
		Only string   `yaml:"only"`
	}
	var v, s, e, bad twin
	var ref struct {
		L []string `yaml:"l"`
		T twin     `yaml:"t"`
	}
	d := decodeInto(t, "one:\n  - a\n  - b\n", &v)
	expectDiags(t, d.diags)
	expectPos(t, d.src, "one[1]", 3, 5)
	if v.One != "" || len(v.Many) != 2 || v.Many[1] != "b" {
		t.Errorf("list: %+v", v)
	}
	decodeInto(t, "one: a\n", &s)
	if s.One != "a" || s.Many != nil {
		t.Errorf("string: %+v", s)
	}
	decodeInto(t, "one: []\n", &e)
	if e.Many == nil || len(e.Many) != 0 {
		t.Errorf("empty list: %+v", e)
	}
	expectDiags(t, decodeInto(t, "l: &x [a, b]\nt: {one: *x}\n", &ref).diags)
	if len(ref.T.Many) != 2 {
		t.Errorf("alias: %+v", ref)
	}
	expectDiags(t, decodeInto(t, "one: {a: b}\nonly: [a]\n", &bad).diags, "MFP-004 1:6", "MFP-004 2:7")
}
