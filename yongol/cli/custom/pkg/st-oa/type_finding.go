//ff:func feature=stoa type=util control=sequence
//ff:what typeFinding — 형이 맞지 않는 값 하나의 발견(무엇이 어떤 형인데 받는 쪽은 어떤 형)
package stoa

import (
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// typeFinding reports a value of type have given to something of type
// want.
func typeFinding(at diagnostic.Pos, what string, have *vtype, target string, want *vtype) finding {
	return finding{
		Pos:     at,
		Message: what + " is " + typeText(have) + ", but the " + target + " is " + typeText(want),
		Advice:  "Pass a value of the type the receiving side declares (read another field, or change the schema), or convert it in the component.",
	}
}
