//ff:type feature=oatg type=model
//ff:what shape — 응답 값이 convert.Fit에 닿을 때의 JSON 꼴(형, 문자열 format, 문자열 리터럴이면 그 값; 형이 빈 값이면 모름)
package oatg

// shape is the JSON form of a response value, traced from its source:
// its JSON type (string, integer, number, boolean, object, array, null;
// "" when not traced), the OpenAPI format a string is known to hold, and
// for a string literal its text (Literal true), which is checked against
// the target format itself.
type shape struct {
	Type    string
	Format  string
	Literal bool
	Value   string
}
