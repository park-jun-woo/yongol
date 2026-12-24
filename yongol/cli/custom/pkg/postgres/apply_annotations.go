//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what applyAnnotations — 표시마다 검사하고, 대상이 없거나 맞지 않으면 진단, 맞으면 적용한다
package postgres

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// applyAnnotations applies the annotations of one comment to el. An
// annotation with no target, or whose tag cannot annotate el, is reported.
func applyAnnotations(f *sourceFile, el element, found bool, anns []annotation) {
	for _, a := range anns {
		spec, ok := checkAnnotation(f, a)
		switch {
		case !ok:
		case !found:
			f.report(a.offset, schema.CodeOrphanAnnotation, "@"+a.tag+" annotates nothing: put it at the end of the line it annotates or on the line directly above it")
		case !slices.Contains(spec.targets, el.kind):
			f.report(a.offset, schema.CodeMisplacedAnnotation, "@"+a.tag+" cannot annotate "+el.what)
		default:
			applyAnnotation(f, el, a)
		}
	}
}
