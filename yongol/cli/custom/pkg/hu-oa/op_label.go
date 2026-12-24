//ff:func feature=huoa type=util control=sequence
//ff:what opLabel — 메시지에 쓰는 operation 이름(operationId, 메서드와 경로; app은 위치의 파일 경로가 말한다)
package huoa

// opLabel names o in a message: its operationId when it has one, and its
// method and route. The app is not named: the position is a file under
// specs/<app>/.
func opLabel(o operation) string {
	s := o.Method + " " + o.Route
	if o.ID != "" {
		s = o.ID + " (" + s + ")"
	}
	return s
}
