//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what multilineAttributes — 줄 끝까지 ","로 나뉜 속성(escape, novariable). 다른 이름은 회복 불가
package hurl

import "strings"

// multilineAttributes reads the comma separated attributes up to the end of
// the line. Only "escape" and "novariable" exist.
func multilineAttributes(r *reader) ([]string, *parseError) {
	var attrs []string
	zeroOrMoreSpaces(r)
	for c, ok := r.peek(); ok && c != '\n' && c != '\r'; c, ok = r.peek() {
		pos := r.here()
		attr := strings.TrimSpace(r.readWhile(func(c rune) bool { return c != ',' && c != '\r' && c != '\n' }))
		if attr != "escape" && attr != "novariable" {
			return nil, &parseError{pos: pos, kind: errMultilineAttribute, arg: attr}
		}
		attrs = append(attrs, attr)
		_ = tryLiteral(r, ",")
	}
	return attrs, nil
}
