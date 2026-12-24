//ff:func feature=tgmo type=util control=sequence
//ff:what outputKeys — do 출력 하나가 맥락에 쓰는 값의 키 집합(모델 결과 result를 최상위 키에 쓸 때만, 그 밖은 모름)
package tgmo

import "github.com/tangine/tangcore/go/pkg/ast"

// outputKeys returns the keys of the value output o of c writes: known
// only when c calls a known model query and o writes its result to a
// top-level key.
func outputKeys(c call, o ast.DoOutput) (map[string]bool, bool) {
	if c.Query == nil || o.Name != "result" || o.Sub != "" {
		return nil, false
	}
	return resultKeys(c.Query)
}
