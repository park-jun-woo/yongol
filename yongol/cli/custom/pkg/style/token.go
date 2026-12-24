//ff:type feature=style type=model
//ff:what Token — @theme 토큰 하나(이름, 네임스페이스·키·하위 속성 분류, 값, 위치)
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Token is one `--name: value;` of an @theme block. Name is split by the
// Tailwind v4 theme namespaces (longest match): --color-primary is
// Namespace "color", Key "primary"; --text-xl--line-height is Namespace
// "text", Key "xl", Sub "line-height"; the bare --spacing is Namespace
// "spacing" with an empty Key. A namespace reset (--color-*: initial,
// --*: initial) has Reset set and Key "*". Namespace is empty when the
// name matches no namespace (CSV-002).
type Token struct {
	Name      string
	Namespace string
	Key       string
	Sub       string
	Reset     bool
	Value     string // whitespace collapsed, comments dropped
	Pos       diagnostic.Pos
	ValuePos  diagnostic.Pos
}
