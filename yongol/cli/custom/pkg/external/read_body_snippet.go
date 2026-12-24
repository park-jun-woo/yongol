//ff:func feature=external type=util control=sequence
//ff:what readBodySnippet — 본문을 limit 바이트까지 읽어 한 줄로(넘치면 ...)
package external

import (
	"io"
	"strings"
)

// readBodySnippet reads up to limit bytes of r and returns them trimmed on
// one line, "..." appended when r had more. Read errors are ignored.
func readBodySnippet(r io.Reader, limit int) string {
	buf := make([]byte, limit+1)
	n, _ := io.ReadFull(r, buf)
	more := n > limit
	if more {
		n = limit
	}
	s := strings.Join(strings.Fields(string(buf[:n])), " ")
	if more {
		s += "..."
	}
	return s
}
