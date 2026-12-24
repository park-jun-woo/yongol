//ff:func feature=style type=util control=sequence
//ff:what cliMessage — Tailwind CLI 출력에서 색 코드를 떼고 마지막 "Error: " 뒤 한 줄을 꺼낸다
package style

import "strings"

// cliMessage extracts the error of a failed Tailwind CLI run: ANSI colors
// stripped (the CLI colors even when output is not a terminal), the line
// after the last "Error: ", or the whole trimmed output when there is none.
func cliMessage(out []byte) string {
	s := ansiRe.ReplaceAllString(string(out), "")
	i := strings.LastIndex(s, "Error: ")
	if i < 0 {
		return strings.TrimSpace(s)
	}
	line, _, _ := strings.Cut(s[i+len("Error: "):], "\n")
	return strings.TrimSpace(line)
}
