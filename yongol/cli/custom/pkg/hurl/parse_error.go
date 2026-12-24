//ff:type feature=hurl type=parser
//ff:what parseError — 위치·회복 가능 여부·종류·인자·라이브러리 원문을 가진 파싱 오류
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// parseError is a failure of one parse function. A recoverable error lets
// the caller backtrack and try something else (an optional part, the next
// alternative of a choice, the end of a repetition); a non-recoverable one
// is a syntax error of the file. arg is the detail the message needs (the
// expected literal, the bad name, ...). basis is the text of the library
// error the message was reworded from (Go's regexp error), or "".
type parseError struct {
	pos         diagnostic.Pos
	recoverable bool
	kind        errKind
	arg         string
	basis       string
}
