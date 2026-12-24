//ff:func feature=hurl type=parser control=sequence
//ff:what multilineXML — ```xml 여러 줄 글
package hurl

// multilineXML reads the rest of a "```xml" multiline string.
func multilineXML(r *reader) (Value, *parseError) {
	return multilineText(r, "xml")
}
