//ff:type feature=features type=model
//ff:what dataRef — data와 transaction을 가진 항목 하나(op 또는 구독 처리기)를 검사용으로 펼친 것
package features

// dataRef is one op or topic handler flattened out for the rules that
// read data and transaction the same way for both: its key path, what it
// is ("op" or "handle"), its name and those two keys.
type dataRef struct {
	Path        string
	What        string
	Name        string
	Data        map[string]CRUD
	Transaction *bool
}
