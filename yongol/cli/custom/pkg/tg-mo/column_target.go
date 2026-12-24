//ff:func feature=tgmo type=util control=selection
//ff:what columnTarget — DDL 열 형이 매개변수로 받는 꼴(배열은 array, 시간·간격·비트·기타·열거형은 모름)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// columnTarget returns the target kind of a parameter sqlc types after
// column c. time, interval, bit and the unclassified types (enums, inet,
// ...) are targetUnknown: their pgtype or enum types take other shapes.
func columnTarget(c schema.Column) targetKind {
	if c.Type.ArrayDims > 0 {
		return targetArray
	}
	switch c.Type.Kind {
	case schema.KindInteger:
		return targetInteger
	case schema.KindFloat:
		return targetFloat
	case schema.KindDecimal:
		return targetDecimal
	case schema.KindBoolean:
		return targetBool
	case schema.KindString, schema.KindUUID, schema.KindDate, schema.KindTimestamp:
		return targetString
	case schema.KindBytes:
		return targetBytes
	case schema.KindJSON:
		return targetJSON
	default:
		return targetUnknown
	}
}
