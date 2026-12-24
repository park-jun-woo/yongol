//ff:func feature=tgmo type=util control=selection
//ff:what columnValue — model do 결과의 DDL 열 값이 맥락에 쓰이는 꼴(numeric·bytea·json·시간 등은 모름)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// columnValue returns the value kind a model do result writes for column
// c (the row's JSON through convert.Kebab). numeric is valueUnknown (an
// override may write it as a string), and so are bytea and json (base64
// strings), time, interval and the unclassified types.
func columnValue(c schema.Column) valueKind {
	if c.Type.ArrayDims > 0 {
		return valueArray
	}
	switch c.Type.Kind {
	case schema.KindInteger:
		return valueInteger
	case schema.KindFloat:
		return valueNumber
	case schema.KindBoolean:
		return valueBool
	case schema.KindString, schema.KindUUID, schema.KindDate, schema.KindTimestamp:
		return valueString
	default:
		return valueUnknown
	}
}
