//ff:type feature=manifest type=model
//ff:what Claim — 클레임 하나(JSON 키와 Go 타입). manifest에는 "col:type"으로 적는다
package manifest

// Claim is one entry of backend.auth.claims, written "key:type" (for
// example "id:int64", "roles:[]string"). Key is the JWT claim JSON key and
// the user_table column; Type is empty when the author wrote only "key".
type Claim struct {
	Key  string
	Type string
}
