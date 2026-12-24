//ff:func feature=asyncapi type=util control=sequence
//ff:what receivePath — receive 오퍼레이션에 대응하는 features path("RECEIVE <주소>")
package asyncapi

func receivePath(o *Operation) string { return "RECEIVE " + o.Channel.Address }
