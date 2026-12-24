//ff:func feature=cli type=util control=iteration dimension=1
//ff:what printSection — 제목과 들여 쓴 본문을 찍는다(본문이 비면 아무것도 안 찍음)
package cli

import (
	"fmt"
	"io"
	"strings"
)

// printSection prints a blank line, the title and body indented by two
// spaces; nothing when body is empty.
func printSection(w io.Writer, title, body string) {
	body = strings.TrimRight(body, "\n")
	if body == "" {
		return
	}
	fmt.Fprintf(w, "\n%s:\n", title)
	for _, line := range strings.Split(body, "\n") {
		fmt.Fprintln(w, strings.TrimRight("  "+line, " "))
	}
}
