//ff:func feature=style type=test control=sequence
//ff:what parser.variantRule — ; 없이 끝(원문 끝, } 앞)난 @custom-variant dark는 CSP-002, 다크 변형은 담지 않는다
package style

import "testing"

func TestParserVariantRuleUnclosed(t *testing.T) {
	s, diags := Parse("style.css", []byte("@custom-variant dark (&:where(.dark, .dark *))"))
	expectDiags(t, diags, "CSP-002 1:1")
	if s.Dark != nil {
		t.Errorf("dark = %+v", s.Dark)
	}
	_, diags = Parse("style.css", []byte("@custom-variant dark (&:where(.dark, .dark *))\n}"))
	expectDiags(t, diags, "CSP-002 1:1", "CSP-002 2:1")
	s = mustParse(t, "@custom-variant dark ( &:where(.dark, .dark *) );")
	if s.Dark == nil || s.Dark.Selector != "&:where(.dark, .dark *)" {
		t.Errorf("selector not trimmed: %+v", s.Dark)
	}
}
