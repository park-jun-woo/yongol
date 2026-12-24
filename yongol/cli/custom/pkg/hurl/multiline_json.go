//ff:func feature=hurl type=parser control=sequence
//ff:what multilineJSON — ```json 여러 줄 글
package hurl

// multilineJSON reads the rest of a "```json" multiline string.
func multilineJSON(r *reader) (Value, *parseError) {
	return multilineText(r, "json")
}
