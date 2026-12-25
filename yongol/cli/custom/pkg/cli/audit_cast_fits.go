//ff:func feature=cli type=util control=sequence
//ff:what auditCastFits — 형 변환이 값을 바꾸지 않는가(길이·정밀도 없이 열과 같은 형, 또는 문자열끼리·정수끼리)
package cli

import (
	"strings"

	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// auditCastFits reports whether a cast to tn keeps the value stored in
// column c: the type of c itself, or another type of its family
// (auditCastKind), both arrays or neither. A cast with a modifier
// (varchar(10), numeric(10,2)) may cut the value and does not fit.
func auditCastFits(tn *pg.TypeName, c *schema.Column) bool {
	if len(tn.GetTypmods()) > 0 || (len(tn.GetArrayBounds()) > 0) != (c.Type.ArrayDims > 0) {
		return false
	}
	var parts []string
	for _, n := range tn.GetNames() {
		parts = append(parts, n.GetString_().GetSval())
	}
	name := strings.TrimPrefix(strings.Join(parts, "."), "pg_catalog.")
	declared, _, _ := strings.Cut(strings.TrimRight(c.RawType, "[]"), "(")
	return name == declared || auditCastKind(name) == c.Type.Kind
}
