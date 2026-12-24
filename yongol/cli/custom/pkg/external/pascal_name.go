//ff:func feature=external type=util control=iteration dimension=1
//ff:what pascalName — operationId를 Go 공개 이름으로: 글자·숫자 아닌 것에서 끊고 조각마다 첫 글자를 대문자로(getStatus → GetStatus)
package external

import (
	"strings"
	"unicode"
)

// pascalName writes an operationId in PascalCase: it is cut at every rune
// that is neither a letter nor a digit and each piece gets an upper case
// first letter, the rest kept (getStatus → GetStatus, list-pets →
// ListPets, pets.find_by_id → PetsFindById).
func pascalName(id string) string {
	var b strings.Builder
	for _, part := range strings.FieldsFunc(id, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		rs := []rune(part)
		b.WriteRune(unicode.ToUpper(rs[0]))
		b.WriteString(string(rs[1:]))
	}
	return b.String()
}
