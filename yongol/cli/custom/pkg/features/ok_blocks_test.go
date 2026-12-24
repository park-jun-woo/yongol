//ff:func feature=features type=test-helper control=iteration dimension=1
//ff:what okBlocks — 마크다운에서 info string 둘째 낱말이 ok인 코드 블록을 [경로, 본문]으로 뽑는다(경로는 셋째 낱말, 없으면 features.yaml)
package features

import "strings"

// okBlocks extracts the fenced code blocks of md marked "ok" as the second
// word of their info string. The third word, when present, is the block's
// path relative to specs; otherwise the block is features.yaml.
func okBlocks(md string) [][2]string {
	var all, out [][2]string
	var cur *[2]string
	for _, line := range strings.SplitAfter(md, "\n") {
		fields := strings.Fields(strings.TrimPrefix(line, "```"))
		switch {
		case cur != nil && strings.HasPrefix(line, "```"):
			all, cur = append(all, *cur), nil
		case cur != nil:
			cur[1] += line
		case strings.HasPrefix(line, "```") && len(fields) >= 2 && fields[1] == "ok":
			cur = &[2]string{append(fields, FileName)[2], ""}
		case strings.HasPrefix(line, "```"):
			cur = &[2]string{"", ""}
		}
	}
	for _, b := range all {
		if b[0] != "" {
			out = append(out, b)
		}
	}
	return out
}
