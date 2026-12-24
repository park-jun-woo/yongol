//ff:func feature=cli type=util control=sequence
//ff:what phaseOf — 코드의 종류 글자(하이픈 바로 앞, 교차 코드도)가 V면 validate, 그 밖(P·L)은 parse
package cli

import (
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// phaseOf gives the phase of a code from its kind letter, the letter
// right before the hyphen (the last letter when there is none): V is
// validate, P parse. The kind letter of a cross code (FTOAV-001) is its
// fifth letter, not its third. The packages converted here have no lint
// codes.
func phaseOf(code string) diagnostic.Phase {
	i := strings.IndexByte(code, '-')
	if i < 0 {
		i = len(code)
	}
	if i > 2 && code[i-1] == 'V' {
		return diagnostic.PhaseValidate
	}
	return diagnostic.PhaseParse
}
