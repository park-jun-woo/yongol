package hurl

var (
	orderedKinds = []ValueKind{KindInteger, KindFloat, KindString, KindPlaceholder}
	bytesKinds   = []ValueKind{KindString, KindHex, KindBase64}
)

// predicateSpecs lists the predicates of Hurl 6.0.0 in the order hurl_core
// tries them (">=" before ">", "isIsoDate" after "isDate", ...).
var predicateSpecs = []predicateSpec{
	{op: "==", word: "equals", hasValue: true},
	{op: "!=", word: "notEquals", hasValue: true},
	{op: ">=", word: "greaterThanOrEquals", hasValue: true, allowed: orderedKinds},
	{op: ">", word: "greaterThan", hasValue: true, allowed: orderedKinds},
	{op: "<=", word: "lessThanOrEquals", hasValue: true, allowed: orderedKinds},
	{op: "<", word: "lessThan", hasValue: true, allowed: orderedKinds},
	{op: "startsWith", hasValue: true, allowed: bytesKinds},
	{op: "endsWith", hasValue: true, allowed: bytesKinds},
	{op: "contains", hasValue: true, allowed: bytesKinds},
	{op: "includes", hasValue: true},
	{op: "matches", hasValue: true, allowed: []ValueKind{KindString, KindRegex}},
	{op: "isInteger"},
	{op: "isFloat"},
	{op: "isBoolean"},
	{op: "isString"},
	{op: "isCollection"},
	{op: "isDate"},
	{op: "isIsoDate"},
	{op: "exists"},
	{op: "isEmpty"},
	{op: "isNumber"},
}
