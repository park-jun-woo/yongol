//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what newSourceFile — 본문에서 줄 시작 오프셋 표를 만들어 변환 문맥을 연다
package postgres

// newSourceFile returns the conversion context for text, with the byte
// offset of every line start recorded for offset → line:col conversion.
func newSourceFile(path, text string) *sourceFile {
	starts := []int{0}
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	return &sourceFile{path: path, text: text, lineStarts: starts}
}
