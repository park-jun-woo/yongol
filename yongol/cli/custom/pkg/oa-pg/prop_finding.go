//ff:func feature=oapg type=rule control=selection
//ff:what propFinding — 스키마 속성 하나를 같은 이름의 열과 대조해 어긋나면 진단 하나를 만든다(OAPGV-001)
package oapg

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/schema"
)

// propFinding compares property prop of schema name with column c of
// table t and returns the finding when the type or format breaks the
// column's (columnOAType). A property the column type does not constrain
// gives none.
func propFinding(doc *openapi.Document, name, prop string, s *openapi3.Schema, t schema.Table, c schema.Column) (finding, bool) {
	want, ok := columnOAType(c)
	if !typeMismatch(s, want, ok) {
		return finding{}, false
	}
	got := describe(propType(s), s.Format)
	wanted := describe(want.Type, want.Format)
	advice := "write the property as " + wanted
	if want.Text && propType(s) == "string" {
		wanted += " without format date-time or date"
		advice = "make column " + t.Name + "." + c.Name + " TIMESTAMPTZ (or DATE) when it holds a time, or drop the date format"
	}
	return finding{
		Pos:     propPos(doc, s),
		Message: "schema " + name + " property " + prop + " is " + got + ", but column " + t.Name + "." + c.Name + " (" + c.RawType + ") requires " + wanted,
		Advice:  advice,
	}, true
}
