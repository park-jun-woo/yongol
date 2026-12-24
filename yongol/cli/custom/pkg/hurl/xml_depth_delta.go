//ff:func feature=hurl type=util control=selection
//ff:what xmlDepthDelta — 여는 태그 +1, 닫는 태그 -1, 그 밖 0
package hurl

import "encoding/xml"

// xmlDepthDelta is the change of element depth a token makes.
func xmlDepthDelta(tok xml.Token) int {
	switch tok.(type) {
	case xml.StartElement:
		return 1
	case xml.EndElement:
		return -1
	}
	return 0
}
