//ff:func feature=hurl type=test control=sequence
//ff:what responseCaptures — 응답의 [Captures] 구역 항목을 원문 순서로 모으고 다른 구역은 뺀다
package hurl

import "testing"

func TestResponseCaptures(t *testing.T) {
	r := &Response{Sections: []Section{
		{Kind: SectionCaptures, Captures: []Capture{{Query: Query{Type: "a"}}}},
		{Kind: SectionAsserts, Asserts: []Assert{{}}},
		{Kind: SectionCaptures, Captures: []Capture{{Query: Query{Type: "b"}}, {Query: Query{Type: "c"}}}},
	}}
	got := responseCaptures(r)
	if len(got) != 3 || got[0].Query.Type != "a" || got[2].Query.Type != "c" {
		t.Errorf("captures = %+v", got)
	}
	if got := responseCaptures(&Response{}); got != nil {
		t.Errorf("none: %v", got)
	}
}
