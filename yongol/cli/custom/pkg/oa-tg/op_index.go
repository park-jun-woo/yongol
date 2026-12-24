//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what opIndex — operationId에서 operation으로 가는 표(같은 이름이 둘이면 app·경로·메서드 순 앞 것, 이름 없는 operation은 뺀다)
package oatg

// opIndex maps each operationId of ops to its operation. ops is in app,
// route and method order, so when an operationId appears twice the first
// operation wins; an operation without an operationId is left out.
func opIndex(ops []operation) map[string]*operation {
	out := map[string]*operation{}
	for i := range ops {
		if _, seen := out[ops[i].ID]; ops[i].ID != "" && !seen {
			out[ops[i].ID] = &ops[i]
		}
	}
	return out
}
