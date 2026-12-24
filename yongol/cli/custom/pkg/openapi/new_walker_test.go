//ff:func feature=openapi type=test-helper control=sequence
//ff:what newWalker — 시험용 extensionWalker(파일 f.yaml, 알려진 확장 목록)
package openapi

// newWalker returns an empty walker for file "f.yaml".
func newWalker() *extensionWalker {
	return &extensionWalker{path: "f.yaml", seen: map[walkKey]bool{}, known: knownExtensions()}
}
