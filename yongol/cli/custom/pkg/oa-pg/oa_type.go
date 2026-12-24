//ff:type feature=oapg type=model
//ff:what oaType — 열 타입이 요구하는 OpenAPI type·format(format이 빈 글자면 아무 format, 글자 열은 날짜 format 금지·JSON 글자 허용)
package oapg

// oaType is the OpenAPI type and format a column type requires. An empty
// Format accepts any format. A character column (Text) rejects the
// formats date-time and date, and also takes array and object: a JSON
// document kept as text that a query casts (::json).
type oaType struct {
	Type   string
	Format string
	Text   bool
}
