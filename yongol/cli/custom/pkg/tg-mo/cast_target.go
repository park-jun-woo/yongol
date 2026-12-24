//ff:func feature=tgmo type=util control=selection
//ff:what castTarget — 형 변환(@x::int8) 형 이름이 매개변수로 받는 꼴(배열 형은 array, 모르는 형은 모름)
package tgmo

import "strings"

// castTarget returns the target kind of a parameter cast to the type
// whose last name part is name (pg_catalog.int8 → int8); array is set for
// an array type (int8[]).
func castTarget(name string, array bool) targetKind {
	if array {
		return targetArray
	}
	switch strings.ToLower(name) {
	case "int2", "int4", "int8", "smallint", "integer", "int", "bigint":
		return targetInteger
	case "float4", "float8", "real":
		return targetFloat
	case "numeric", "decimal":
		return targetDecimal
	case "bool", "boolean":
		return targetBool
	case "text", "varchar", "bpchar", "uuid", "date", "timestamp", "timestamptz":
		return targetString
	case "bytea":
		return targetBytes
	case "json", "jsonb":
		return targetJSON
	default:
		return targetUnknown
	}
}
