//ff:func feature=postgres type=parser control=sequence
//ff:what checkRenameTarget — @rename to=가 붙은 대상 이름과 다르면 진단한다
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// checkRenameTarget reports an @rename whose optional to= differs from
// the name of the element it is attached to: the new name is that
// element's name.
func checkRenameTarget(f *sourceFile, a annotation, name string) {
	to, ok := a.args["to"]
	if a.tag == "rename" && ok && to != name {
		f.report(a.offset, schema.CodeAnnotationArgs, "@rename to="+to+" does not match the annotated name "+name)
	}
}
