//ff:func feature=hurl type=parser control=sequence
//ff:what quotedTemplate — "..." 템플릿
package hurl

// quotedTemplate reads a double-quoted template.
func quotedTemplate(r *reader) (Template, *parseError) {
	return delimitedTemplate(r, "\"", "\"")
}
