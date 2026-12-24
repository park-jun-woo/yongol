//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what reportOptions — 쓰인 미지원 절마다 진단을 남긴다
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// reportOptions reports every set option at offset, naming where it
// occurred (e.g. "CREATE TABLE", "column \"email\"").
func reportOptions(f *sourceFile, offset int, where string, opts []option) {
	for _, o := range opts {
		if o.set {
			f.report(offset, schema.CodeUnsupportedClause, o.name+" in "+where+" is not supported")
		}
	}
}
