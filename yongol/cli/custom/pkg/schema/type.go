//ff:type feature=schema type=model
//ff:what Type — DB 중립 열 타입 분류(종류, 폭, 길이, 정밀도, 시간대, 배열 차원)
package schema

// Type classifies a column type independently of the database. Fields
// that do not apply to Kind are zero. The dialect's own spelling is kept
// in Column.RawType.
type Type struct {
	Kind      TypeKind
	Bits      int  // KindInteger: 16, 32 or 64. KindFloat: 32 or 64
	Length    int  // KindString, KindBytes, KindBit: declared maximum length; 0 = not declared (unbounded)
	Precision int  // KindDecimal: declared precision; 0 = not declared
	Scale     int  // KindDecimal: declared scale
	TimeZone  bool // KindTime, KindTimestamp: the value carries a time zone
	ArrayDims int  // number of array dimensions; 0 = not an array
}
