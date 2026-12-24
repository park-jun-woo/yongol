//ff:func feature=postgres type=parser control=sequence
//ff:what addAnnotationArg — 표시에 key=value 인자를 더하고, 같은 key가 이미 있으면 진단한다
package postgres

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/expression"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// addAnnotationArg records key=value on a. A key given twice is reported
// at offset and the first value is kept.
func addAnnotationArg(f *sourceFile, a *annotation, key, value string, offset int) {
	duplicate, _ := expression.HasKey(nil, tangine.Backing{
		tangine.InSpec{Name: "value", Value: a.args},
		tangine.InSpec{Name: "key", Value: key},
	})
	if duplicate > 0 {
		f.report(offset, schema.CodeAnnotationArgs, "@"+a.tag+" argument "+key+" given twice")
		return
	}
	a.args[key] = value
}
