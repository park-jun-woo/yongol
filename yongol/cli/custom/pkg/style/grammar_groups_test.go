//ff:func feature=style type=test-helper control=iteration dimension=1
//ff:what grammarGroups — 문법서의 ok 코드 블록마다 앱 폴더 트리 하나(style.css → 내용)를 만든다
package style

import (
	"regexp"
)

// grammarGroups extracts the ok code blocks of doc (```css ok) as app
// folder trees: each block is the app's style.css of its own tree.
func grammarGroups(doc string) []map[string]string {
	re := regexp.MustCompile("(?ms)^```css ok\\n(.*?)^```$")
	var groups []map[string]string
	for _, m := range re.FindAllStringSubmatch(doc, -1) {
		groups = append(groups, map[string]string{FileName: m[1]})
	}
	return groups
}
