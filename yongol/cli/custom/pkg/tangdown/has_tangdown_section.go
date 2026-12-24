//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what hasTangdownSection — 원문에 `## tangdown:` 절 머리가 한 줄이라도 있는가
package tangdown

import (
	"bytes"
	"strings"
)

// hasTangdownSection reports whether src has at least one line starting with
// "## tangdown:" (after leading blanks). Every .md under services/ is a TANGDOWN
// document; one without any tangdown section is ordinary markdown (a README)
// and is reported (YGP-003) instead of being parsed or skipped silently.
func hasTangdownSection(src []byte) bool {
	for _, line := range bytes.Split(src, []byte("\n")) {
		if strings.HasPrefix(strings.TrimSpace(string(line)), "## tangdown:") {
			return true
		}
	}
	return false
}
