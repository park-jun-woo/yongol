//ff:func feature=oapg type=util control=selection
//ff:what columnOAType — DDL 열 타입이 요구하는 OpenAPI type·format(대조하지 않는 타입은 false)
package oapg

import "github.com/park-jun-woo/yongol/pkg/schema"

// integerFormats is the format of an integer column by its bits; SMALLINT
// (16) takes any format.
var integerFormats = map[int]string{64: "int64", 32: "int32"}

// columnOAType returns the OpenAPI type and format column c requires
// (legacy XDO-77, with DATE and the date formats of a text column added).
// Arrays and the kinds not listed (numeric, json, bytes, time, interval,
// bit, unclassified) are not compared.
func columnOAType(c schema.Column) (oaType, bool) {
	if c.Type.ArrayDims > 0 {
		return oaType{}, false
	}
	switch c.Type.Kind {
	case schema.KindInteger:
		return oaType{Type: "integer", Format: integerFormats[c.Type.Bits]}, true
	case schema.KindFloat:
		return oaType{Type: "number", Format: "double"}, true
	case schema.KindBoolean:
		return oaType{Type: "boolean"}, true
	case schema.KindString:
		return oaType{Type: "string", Text: true}, true
	case schema.KindDate:
		return oaType{Type: "string", Format: "date"}, true
	case schema.KindTimestamp:
		return oaType{Type: "string", Format: "date-time"}, true
	case schema.KindUUID:
		return oaType{Type: "string", Format: "uuid"}, true
	}
	return oaType{}, false
}
