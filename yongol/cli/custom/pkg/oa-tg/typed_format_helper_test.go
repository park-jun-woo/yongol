//ff:func feature=oatg type=util control=sequence
//ff:what typedFormat — oapi-codegen이 문자열이 아닌 Go 형을 주는 문자열 format이면 참(date-time·date·uuid)
package oatg

// typedFormat reports whether oapi-codegen gives a string of format f its
// own Go type, whose JSON decoding parses the text: date-time (time.Time),
// date (openapi_types.Date) and uuid (openapi_types.UUID).
func typedFormat(f string) bool {
	return f == "date-time" || f == "date" || f == "uuid"
}
