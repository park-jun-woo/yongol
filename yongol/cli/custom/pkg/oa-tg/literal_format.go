//ff:func feature=oatg type=util control=selection
//ff:what literalFormat — 문자열 리터럴이 그 format의 oapi-codegen 형으로 읽히는지(date-time은 RFC 3339, date는 YYYY-MM-DD, uuid는 8-4-4-4-12 16진)
package oatg

import (
	"regexp"
	"time"
)

// uuidText is the text form of a UUID the response type reads.
var uuidText = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// literalFormat reports whether the string literal v decodes into the Go
// type oapi-codegen gives format f (typedFormat): time.Time reads RFC
// 3339, openapi_types.Date YYYY-MM-DD and openapi_types.UUID the 8-4-4-4-12
// hex form. Any other format is a plain string and takes every text.
func literalFormat(v, f string) bool {
	switch f {
	case "date-time":
		_, err := time.Parse(time.RFC3339, v)
		return err == nil
	case "date":
		_, err := time.Parse(time.DateOnly, v)
		return err == nil
	case "uuid":
		return uuidText.MatchString(v)
	default:
		return true
	}
}
