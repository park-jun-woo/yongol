//ff:func feature=external type=generator control=iteration dimension=2
//ff:what operations — 문서의 operation을 경로 순·메서드 순으로 do로 만든다. 만들 수 없는 것은 까닭과 함께 건너뛴다
package external

import (
	"fmt"
	"sort"

	"github.com/getkin/kin-openapi/openapi3"
)

// operations builds a do for every operation of doc, paths sorted, methods
// in httpMethods order. An operation that cannot become a do (buildOperation
// error), or whose function or file name is taken by an earlier one, is
// skipped: skipped gets "<METHOD> <path>: <reason>".
func operations(doc *openapi3.T) (ops []operation, skipped []string) {
	if doc.Paths == nil {
		return nil, nil
	}
	paths := doc.Paths.Map()
	keys := make([]string, 0, len(paths))
	for k := range paths {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	taken := map[string]bool{"Funcs": true, "Init": true, reservedFile("funcs"): true, reservedFile("client"): true}
	for _, path := range keys {
		item := paths[path]
		for _, method := range httpMethods {
			op := item.GetOperation(method)
			if op == nil {
				continue
			}
			o, err := buildOperation(doc, item, op, method, path)
			if err == nil && (taken[o.Name] || taken[o.File]) {
				err = fmt.Errorf("function %s or file %s is taken", o.Name, o.File)
			}
			if err != nil {
				skipped = append(skipped, fmt.Sprintf("%s %s: %v", method, path, err))
				continue
			}
			taken[o.Name], taken[o.File] = true, true
			ops = append(ops, o)
		}
	}
	return ops, skipped
}
