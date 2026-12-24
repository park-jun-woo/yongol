//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what checkAnnotationArgs — 모르는 인자와 빠진 필수 인자를 진단한다
package postgres

import (
	"slices"
	"sort"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// checkAnnotationArgs reports every argument the tag does not take and
// every required argument that is missing or empty. It returns true when
// there was nothing to report.
func checkAnnotationArgs(f *sourceFile, a annotation, spec tagSpec) bool {
	ok := true
	keys := make([]string, 0, len(a.args))
	for k := range a.args {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !slices.Contains(spec.required, k) && !slices.Contains(spec.optional, k) {
			f.report(a.offset, schema.CodeAnnotationArgs, "@"+a.tag+" takes no argument "+k)
			ok = false
		}
	}
	for _, k := range spec.required {
		if a.args[k] == "" {
			f.report(a.offset, schema.CodeAnnotationArgs, "@"+a.tag+" requires "+k+"=<value>")
			ok = false
		}
	}
	return ok
}
