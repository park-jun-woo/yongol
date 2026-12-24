//ff:type feature=style type=model
//ff:what Variant — @custom-variant dark 선언(전략, 선택자, 위치)
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Variant is the `@custom-variant dark (<selector>);` declaration. Only the
// two forms of the Tailwind v4 dark mode documentation are read: a .dark
// class (DarkClass) or a data-theme=dark attribute (DarkData) on an
// ancestor.
type Variant struct {
	Name     string // always "dark"
	Selector string // the selector inside the parentheses, whitespace collapsed
	Strategy string // DarkClass or DarkData
	Pos      diagnostic.Pos
}
