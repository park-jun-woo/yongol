//ff:func feature=tgmo type=util control=sequence
//ff:what transitionKey — 자원 테이블 키와 사안 이름을 한 키로
package tgmo

// transitionKey joins a resource table key and a case name of its
// document.
func transitionKey(table, name string) string {
	return table + "\x00" + name
}
