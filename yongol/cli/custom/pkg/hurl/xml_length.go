//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what xmlLength — 글 머리의 XML 문서가 뿌리 요소 끝까지 몇 바이트인지(실패면 오류 위치)
package hurl

import (
	"encoding/xml"
	"io"
	"strings"
)

// xmlLength decodes the XML document at the start of s and returns the
// byte length up to the end tag of its root element. On a malformed or
// unfinished document ok is false and n is the offset of the failure.
func xmlLength(s string) (n int, ok bool) {
	dec := xml.NewDecoder(strings.NewReader(s))
	dec.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }
	depth := 0
	for {
		tok, err := dec.Token()
		if err != nil {
			return min(int(dec.InputOffset()), len(s)), false
		}
		depth += xmlDepthDelta(tok)
		if _, end := tok.(xml.EndElement); end && depth == 0 {
			return int(dec.InputOffset()), true
		}
	}
}
