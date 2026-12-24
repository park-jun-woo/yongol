//ff:type feature=style type=model
//ff:what Utility — @apply 안 유틸리티 하나(원문, 변형, 바탕 이름, 중요 표시, 위치)
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Utility is one whitespace-separated class of an @apply. Text is the
// class as written, e.g. "dark:hover:bg-primary/90!". Variants are the
// colon-separated prefixes in order ("dark", "hover"), Base is the rest
// without the important mark ("bg-primary/90").
type Utility struct {
	Text      string
	Variants  []string
	Base      string
	Important bool
	Pos       diagnostic.Pos

	off int // byte offset of Text in the sheet, for Build
}
