//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what withFeature — 쿼리마다 출처 feature 폴더 이름(Query.Feature)을 적는다
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// withFeature sets Feature, the feature folder the query file sits in, on
// every query and returns them.
func withFeature(queries []schema.Query, feature string) []schema.Query {
	for i := range queries {
		queries[i].Feature = feature
	}
	return queries
}
