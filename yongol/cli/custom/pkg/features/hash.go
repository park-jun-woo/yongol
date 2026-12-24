//ff:func feature=features type=util control=iteration dimension=1
//ff:what Hash — 정규화한 모델에서 feature별 해시와 카탈로그 전체 해시를 계산해 Lock으로
package features

// Hash computes the approval lock of doc from its normalized model: one
// hash per feature (its fields, its ops sorted by op, and the definitions
// of the tables its ops' data names) and one for the whole file (every
// table, used or not, and the feature hashes). File bytes, key order,
// quoting, comments, the order of features, ops and set-like lists, and
// how a catalog folder is split into files (their names and order) do not
// change a hash. doc must pass Check: with duplicate feature ids the later
// feature wins.
func Hash(doc *Document) Lock {
	feats := make(map[string]string, len(doc.Features))
	for _, f := range doc.Features {
		feats[f.ID] = digest(canonFeatureOf(doc, f))
	}
	total := digest(canonDocument{Tables: canonTables(doc, nil), Features: feats})
	return Lock{Hashes: map[string]string{FileName: total}, Features: feats}
}
