//ff:func feature=oapg type=util control=iteration dimension=2
//ff:what columnNames — 스키마가 가리키는 모든 테이블의 열 이름을 모은다
package oapg

import "github.com/park-jun-woo/yongol/pkg/schema"

func columnNames(tables []schema.Table) []string {
	var names []string
	for _, t := range tables {
		for _, c := range t.Columns {
			names = append(names, c.Name)
		}
	}
	return names
}
