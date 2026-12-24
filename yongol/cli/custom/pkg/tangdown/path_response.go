//ff:type feature=tangdown type=model
//ff:what pathResponse — tangstd response 패키지 참조 경로 tangstd/response(응답 do: JSON, NoContent, Redirect, File …)
package tangdown

// pathResponse is the logical See path of tangstd's response package, the
// only way a flow writes its answer (맥락["response"]).
const pathResponse = "tangstd/response"
