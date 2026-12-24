//ff:func feature=openapi type=test-helper control=iteration dimension=1
//ff:what pathDoc — "메서드 경로" 목록으로 3.1.0 문서를 만든다(경로 매개변수는 경로 키에서 선언, operationId는 차례 번호)
package openapi

import (
	"fmt"
	"strings"
)

// pathDoc builds an openapi: 3.1.0 document with one operation per entry
// "METHOD /path": the path parameters are declared from the key, and the
// operationIds are Op1, Op2, ... Entries of one path must be adjacent.
// The first path key is on line 4.
func pathDoc(entries ...string) string {
	var b strings.Builder
	b.WriteString("openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n")
	last := ""
	for i, e := range entries {
		method, key, _ := strings.Cut(e, " ")
		if key != last {
			fmt.Fprintf(&b, "  %s:\n", key)
			last = key
		}
		fmt.Fprintf(&b, "    %s:\n      operationId: Op%d\n", strings.ToLower(method), i+1)
		if names := pathParamNames(key); len(names) > 0 {
			b.WriteString("      parameters:\n")
			for _, n := range names {
				fmt.Fprintf(&b, "        - {name: %s, in: path, required: true, schema: {type: string}}\n", n)
			}
		}
		b.WriteString("      responses:\n        \"200\": {description: ok}\n")
	}
	return b.String()
}
