//ff:func feature=features type=util control=iteration dimension=1
//ff:what canonFeatureOf — feature 하나를 해시용 꼴로(op 정렬, data가 가리키는 테이블 정의와 구독 토픽 포함)
package features

import (
	"slices"
)

// canonFeatureOf normalizes feature f of doc for hashing. Tables its ops
// name in data but doc does not define are left out (FTV-012 reports them).
func canonFeatureOf(doc *Document, f Feature) canonFeature {
	ops := make([]canonOp, 0, len(f.Ops))
	used := map[string]bool{}
	for _, op := range f.Ops {
		path, paths := canonPath(op)
		ops = append(ops, canonOp{Op: op.OperationID, Path: path, Paths: paths, Desc: op.Desc, Data: op.Data, Public: op.Public, Transaction: op.Transaction, Publish: canonPublishes(op.Publish), Diagnostics: op.Diagnostics})
		for table := range op.Data {
			used[table] = true
		}
	}
	slices.SortStableFunc(ops, compareCanonOp)
	topics := canonTopics(f.Topics, used)
	return canonFeature{ID: f.ID, Name: f.Name, Desc: f.Desc, Ops: ops, Tables: canonTables(doc, used), Topics: topics}
}
