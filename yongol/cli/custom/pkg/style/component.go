//ff:type feature=style type=model
//ff:what Component — @layer components의 컴포넌트 클래스 하나(이름, @apply 유틸리티, 위치)
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Component is one `.name { @apply ...; }` of @layer components. Name has
// no leading dot; it is the class STML pages may put in class="...".
type Component struct {
	Name      string
	Pos       diagnostic.Pos // the dot of the selector
	Apply     diagnostic.Pos // the @apply keyword
	Utilities []Utility

	applyOff, applyEnd int // byte span of the @apply statement, ";" included, for Build
}
