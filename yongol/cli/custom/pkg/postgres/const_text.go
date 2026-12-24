//ff:func feature=postgres type=parser control=selection
//ff:what constText — 문자열·정수·실수 상수의 값 문자열
package postgres

import (
	"strconv"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// constText returns the value of a string, integer or numeric constant
// as text. Other constants (booleans, bit strings, NULL) and non-constants
// fail.
func constText(c *pg.A_Const) (string, bool) {
	switch v := c.GetVal().(type) {
	case *pg.A_Const_Sval:
		return v.Sval.GetSval(), true
	case *pg.A_Const_Ival:
		return strconv.Itoa(int(v.Ival.GetIval())), true
	case *pg.A_Const_Fval:
		return v.Fval.GetFval(), true
	}
	return "", false
}
