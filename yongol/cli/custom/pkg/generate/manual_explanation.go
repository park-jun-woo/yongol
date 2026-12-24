//ff:func feature=generate type=util control=iteration dimension=1
//ff:what manualExplanation — 진단 설명 제목을 항목 아래로 내리되 예제 코드 안의 주석은 그대로 둔다.
package generate

import "strings"

func manualExplanation(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	fence := ""
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(t, fence) && strings.Trim(t, fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fence = t[:len(t)-len(strings.TrimLeft(t, t[:1]))]
			continue
		}
		title := strings.TrimLeft(line, "#")
		if level := len(line) - len(title); level > 0 && level < 4 && strings.HasPrefix(title, " ") {
			lines[i] = "####" + title
		}
	}
	return strings.Join(lines, "\n")
}
