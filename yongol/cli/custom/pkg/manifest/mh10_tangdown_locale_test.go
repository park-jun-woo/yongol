//ff:func feature=manifest type=test control=sequence
//ff:what mh10TangdownLocale — ko·en은 통과, 없음·빈 값·다른 값(대소문자 포함)은 backend.tangdown에서 걸린다
package manifest

import "testing"

func TestMh10TangdownLocale(t *testing.T) {
	expectFindings(t, mh10TangdownLocale(testInput(t, "backend:\n  tangdown: ko\n")))
	expectFindings(t, mh10TangdownLocale(testInput(t, "backend:\n  tangdown: en\n")))
	expectFindings(t, mh10TangdownLocale(testInput(t, "kind: Project\n")), "backend.tangdown")
	expectFindings(t, mh10TangdownLocale(testInput(t, "backend:\n  tangdown: \"\"\n")), "backend.tangdown")
	expectFindings(t, mh10TangdownLocale(testInput(t, "backend:\n  tangdown: KO\n")), "backend.tangdown")
	expectFindings(t, mh10TangdownLocale(testInput(t, "backend:\n  tangdown: ja\n")), "backend.tangdown")
}
