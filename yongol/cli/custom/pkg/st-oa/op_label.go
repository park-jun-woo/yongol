//ff:func feature=stoa type=util control=sequence
//ff:what opLabel — 메시지용 operation 이름: "CreatePost (POST /posts)"
package stoa

// opLabel names o in a message: its operationId, method and route.
func opLabel(o operation) string {
	return o.ID + " (" + o.Method + " " + o.Route + ")"
}
