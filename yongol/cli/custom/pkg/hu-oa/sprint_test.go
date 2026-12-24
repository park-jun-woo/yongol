//ff:func feature=huoa type=test-helper control=sequence
//ff:what sprint — 시험 비교용으로 값을 %v 글자로 쓴다
package huoa

import "fmt"

// sprint writes v with %v, for comparing slices in tests.
func sprint(v any) string { return fmt.Sprintf("%v", v) }
