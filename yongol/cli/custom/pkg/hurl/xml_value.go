//ff:func feature=hurl type=parser control=sequence
//ff:what xmlValue — "<"로 시작하는 XML 본문을 뿌리 요소가 닫힐 때까지 읽는다. 잘못된 XML은 회복 불가
package hurl

import (
	"unicode/utf8"
)

// xmlValue reads an XML body: from "<" to the end of the root element, as
// hurl_core does with a libxml SAX parser. Go's encoding/xml stands in for
// libxml, so the accepted documents and error positions may differ at the
// edges. A failure is reported at the last character read, as hurl does.
// Text is the XML source.
func xmlValue(r *reader) (Value, *parseError) {
	pos := r.here()
	if c, ok := r.peek(); !ok || c != '<' {
		return Value{}, &parseError{pos: pos, recoverable: true, kind: errXML}
	}
	rest := string(r.buf[r.idx:])
	n, ok := xmlLength(rest)
	if !ok {
		return Value{}, &parseError{pos: r.posAt(r.idx + max(utf8.RuneCountInString(rest[:n])-1, 0)), kind: errXML}
	}
	r.idx += utf8.RuneCountInString(rest[:n])
	return Value{Pos: pos, Kind: KindXML, Text: rest[:n]}, nil
}
