//ff:type feature=cli type=model
//ff:what cli — yongl 명령줄 자체(YGC 코드)를 explain이 SSOT처럼 찾도록 한 항목. SSOT 목록(ssots)에는 없다
package cli

// cli lets `yongl explain` find the codes of yongl itself (YGC, how yongl
// was called) the way it finds an SSOT's. It is not one of ssots: it has
// no PATH, grammar or check.
var cli = ssot{Name: "yongl", Title: "yongl 명령줄 자체(호출이 잘못됨)", Prefixes: []string{"YG"}, Codes: cliCodeInfos}
