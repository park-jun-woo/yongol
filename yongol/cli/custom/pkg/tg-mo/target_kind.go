//ff:type feature=tgmo type=model
//ff:what targetKind — 쿼리 매개변수의 Go 형(sqlc가 DDL·형 변환에서 끌어냄)을 JSON 받기 꼴로 묶은 것(모르면 빈 값)
package tgmo

// targetKind groups the Go type sqlc (pgx/v5) gives a query parameter by
// what json.Unmarshal into it accepts, which is what convert.Fit does
// with a model do input. targetUnknown means the parameter's type was not
// derived; only a whole reserved root is judged against it.
type targetKind string

// The target kinds and the sqlc Go types behind them (sqlc 1.30, pgx/v5).
const (
	targetUnknown targetKind = ""
	targetInteger targetKind = "integer" // int16/int32/int64, pgtype.Int2/4/8 (smallint, integer, bigint; LIMIT, OFFSET)
	targetFloat   targetKind = "float"   // float32/float64, pgtype.Float4/8 (real, double precision)
	targetDecimal targetKind = "numeric" // pgtype.Numeric (numeric, decimal), often overridden
	targetBool    targetKind = "boolean" // bool, pgtype.Bool
	targetString  targetKind = "text"    // string, pgtype.Text/UUID/Date/Timestamp/Timestamptz (text, varchar, char, uuid, date, timestamp[tz])
	targetBytes   targetKind = "bytea"   // []byte (bytea)
	targetJSON    targetKind = "json"    // []byte (json, jsonb)
	targetArray   targetKind = "array"   // []T (an array column or cast, sqlc.slice)
)
