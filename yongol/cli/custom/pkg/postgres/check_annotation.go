//ff:func feature=postgres type=parser control=sequence
//ff:what checkAnnotation — 표시의 태그를 어휘에서 찾고 인자를 검사한다
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// checkAnnotation looks a's tag up in the vocabulary and checks its
// arguments. It reports an unknown tag or bad arguments and returns false.
func checkAnnotation(f *sourceFile, a annotation) (tagSpec, bool) {
	spec, ok := tagSpecs[a.tag]
	if !ok {
		f.report(a.offset, schema.CodeUnknownAnnotation, "unknown annotation @"+a.tag)
		return tagSpec{}, false
	}
	return spec, checkAnnotationArgs(f, a, spec)
}
