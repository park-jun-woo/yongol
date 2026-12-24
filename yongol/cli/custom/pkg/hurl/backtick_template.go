//ff:func feature=hurl type=parser control=sequence
//ff:what backtickTemplate — `...` 한 줄 템플릿
package hurl

// backtickTemplate reads a one-line backtick template.
func backtickTemplate(r *reader) (Template, *parseError) {
	return delimitedTemplate(r, "`", "`\n")
}
