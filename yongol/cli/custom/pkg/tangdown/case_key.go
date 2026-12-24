//ff:func feature=tangdown type=util control=sequence
//ff:what caseKey — TANGDOWN 패키지 열쇠와 사안 이름으로 사안 색인 열쇠를 만든다
package tangdown

// caseKey is the case index key of case name in the TANGDOWN package pkg
// (Document.packageKey).
func caseKey(pkg, name string) string {
	return pkg + "\x00" + name
}
