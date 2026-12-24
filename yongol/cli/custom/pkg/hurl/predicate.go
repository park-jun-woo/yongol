//ff:type feature=hurl type=model
//ff:what Predicate — 단언의 술어(not, 연산자, 비교값)
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Predicate is the test of an assert. Op is the operator as Hurl 6.0.0
// spells it now ("==", "!=", ">", ">=", "<", "<=", "startsWith",
// "endsWith", "contains", "includes", "matches", "exists", "isEmpty",
// "isInteger", "isFloat", "isBoolean", "isString", "isCollection",
// "isDate", "isIsoDate", "isNumber"); the deprecated word forms ("equals",
// "greaterThan", ...) are read as their operator. Value is nil for the
// predicates that take no value. Pos is the start of the predicate ("not"
// included).
type Predicate struct {
	diagnostic.Pos
	Not   bool
	Op    string
	Value *Value
}
