//ff:func feature=ftoa type=util control=sequence
//ff:what opLabel — 메시지용 operation 이름: "GET /a"(app은 위치의 파일 경로가 말한다)
package ftoa

// opLabel names o in a message: its method and route. The app is not
// named: the position is a file under specs/<app>/.
func opLabel(o operation) string {
	return o.Method + " " + o.Route
}
