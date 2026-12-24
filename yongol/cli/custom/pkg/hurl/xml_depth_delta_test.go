//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what xmlDepthDelta — 여는 태그 +1, 닫는 태그 -1, 글·주석·처리 지시·nil은 0
package hurl

import (
	"encoding/xml"
	"testing"
)

func TestXMLDepthDelta(t *testing.T) {
	cases := []struct {
		name string
		tok  xml.Token
		want int
	}{
		{"start", xml.StartElement{Name: xml.Name{Local: "a"}}, 1},
		{"end", xml.EndElement{Name: xml.Name{Local: "a"}}, -1},
		{"chardata", xml.CharData("x"), 0},
		{"comment", xml.Comment("c"), 0},
		{"procinst", xml.ProcInst{Target: "xml"}, 0},
		{"directive", xml.Directive("DOCTYPE a"), 0},
		{"nil", nil, 0},
	}
	for _, c := range cases {
		if got := xmlDepthDelta(c.tok); got != c.want {
			t.Errorf("xmlDepthDelta(%s) = %d, want %d", c.name, got, c.want)
		}
	}
}
