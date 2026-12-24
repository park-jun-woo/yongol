//ff:type feature=style type=model
//ff:what Sheet — style.css 파일 하나의 모델(import, 다크 모드 변형, 토큰, 컴포넌트 클래스)
package style

// Sheet is one parsed style.css, every list in source order. Theme tokens
// of every @theme block are in Tokens; component classes of every
// @layer components block are in Components.
type Sheet struct {
	File       string
	Imports    []Import
	Dark       *Variant // @custom-variant dark; nil = prefers-color-scheme (DarkMedia)
	Tokens     []Token
	Components []Component

	src   []byte // file bytes, for Build
	lines []int  // byte offset of every line start
}
