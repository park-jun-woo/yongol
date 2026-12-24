//ff:type feature=hurl type=model
//ff:what File — .hurl 파일 하나의 파싱 결과(경로와 요청/응답 항목, 원문 순서)
package hurl

// File is one parsed .hurl file. Entries keep source order. A file that
// failed to parse has no entries; its diagnostic says why.
type File struct {
	Path    string
	Entries []Entry
}
