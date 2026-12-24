//ff:func feature=hurl type=test control=sequence
//ff:what stringValue — 템플릿을 그 위치 그대로 문자열 Value로 감싸는지(조각·자리표시자 보존)
package hurl

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestStringValue(t *testing.T) {
	pos := diagnostic.Pos{File: "t.hurl", Line: 2, Col: 5}
	tmpl := Template{Pos: pos, Parts: []TemplatePart{
		{Text: "id="},
		{Placeholder: &Placeholder{Pos: diagnostic.Pos{File: "t.hurl", Line: 2, Col: 11}, Name: "id"}},
	}}
	v := stringValue(tmpl)
	if v.Pos != pos || v.Kind != KindString {
		t.Fatalf("stringValue: pos %v kind %s, want %v string", v.Pos, v.Kind, pos)
	}
	if v.Template == nil || v.Template.Pos != pos || v.Template.String() != "id={{id}}" {
		t.Fatalf("stringValue: template %+v, want id={{id}} at %v", v.Template, pos)
	}
	if v.Text != "" || v.Placeholder != nil || v.JSON != nil {
		t.Errorf("stringValue: unexpected fields text %q placeholder %v json %v", v.Text, v.Placeholder, v.JSON)
	}
	tmpl.Pos = diagnostic.Pos{}
	if v.Template.Pos != pos {
		t.Errorf("stringValue: template shares the caller's copy, pos now %v", v.Template.Pos)
	}
}
