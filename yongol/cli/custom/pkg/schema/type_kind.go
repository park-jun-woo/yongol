//ff:type feature=schema type=model
//ff:what TypeKind — 중립 타입 종류 열거
package schema

// TypeKind is the dialect-neutral category of a column type.
type TypeKind string

// Type kinds. KindOther covers every type yongol does not classify
// (network addresses, geometric types, user-defined types, ...); the
// dialect spelling in Column.RawType tells them apart.
const (
	KindInteger   TypeKind = "integer"   // fixed-width integer (Bits)
	KindDecimal   TypeKind = "decimal"   // exact numeric (Precision, Scale)
	KindFloat     TypeKind = "float"     // binary floating point (Bits)
	KindBoolean   TypeKind = "boolean"   // true/false
	KindString    TypeKind = "string"    // character data (Length)
	KindBytes     TypeKind = "bytes"     // binary data (Length)
	KindBit       TypeKind = "bit"       // bit string (Length)
	KindDate      TypeKind = "date"      // calendar date
	KindTime      TypeKind = "time"      // time of day (TimeZone)
	KindTimestamp TypeKind = "timestamp" // date and time (TimeZone)
	KindInterval  TypeKind = "interval"  // time span
	KindJSON      TypeKind = "json"      // JSON document (text or binary storage)
	KindUUID      TypeKind = "uuid"      // 128-bit UUID
	KindOther     TypeKind = "other"     // not classified; see Column.RawType
)
