//ff:func feature=asyncapi type=util control=selection
//ff:what literalFormat — 글자로 적은 문자열이 format의 꼴인지(date-time은 RFC 3339, date는 YYYY-MM-DD, uuid는 8-4-4-4-12 16진. 그 밖은 언제나 참. OATGV-006과 같다)
package asyncapi

import (
	"regexp"
	"time"
)

var uuidText = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func literalFormat(text string, format any) bool {
	switch format {
	case "date-time":
		_, err := time.Parse(time.RFC3339, text)
		return err == nil
	case "date":
		_, err := time.Parse(time.DateOnly, text)
		return err == nil
	case "uuid":
		return uuidText.MatchString(text)
	default:
		return true
	}
}
