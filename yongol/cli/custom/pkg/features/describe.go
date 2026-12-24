//ff:func feature=features type=parser control=sequence
//ff:what describe — 진단에 쓸 키 경로 이름(최상위는 "the document")
package features

// describe names a key path in a diagnostic.
func describe(path string) string {
	if path == "" {
		return "the document"
	}
	return path
}
