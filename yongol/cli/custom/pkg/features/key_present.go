//ff:func feature=features type=util control=sequence
//ff:what keyPresent — 테이블이나 처음 본 선언 목록을 맥락에 한 번 묶고 키마다 존재 여부를 판정한다
package features

import (
	"github.com/tangine/tangstd/go/pkg/expression"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// keyPresent binds the map by reference so insertions during the scan are
// visible to HasKey. A present key may hold the zero value.
func keyPresent[V any](values map[string]V) func(string) bool {
	ctx := tangine.NewContext()
	ctx.Set("index", values)
	index := tangine.InSpec{Name: "value", Path: []string{"index"}}
	return func(key string) bool {
		verdict, evidence := expression.HasKey(ctx, tangine.Backing{index, tangine.InSpec{Name: "key", Value: key}})
		if err, ok := evidence.(error); ok {
			// The typed map and key always meet the rule contract. A bad binding
			// is a programming error, not an absent key in the user's catalog.
			panic(err)
		}
		return verdict > 0
	}
}
