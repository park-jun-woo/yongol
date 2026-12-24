//ff:func feature=tgpg type=util control=iteration dimension=2
//ff:what columnNames — 같은 이름 테이블들의 kebab 열 이름
package tgpg

import "github.com/park-jun-woo/yongol/pkg/schema"

// columnNames collects the kebab names across databases.
func columnNames(defs []schema.Table) []string {
	var names []string
	for _, d := range defs {
		for _, c := range d.Columns {
			names = append(names, kebab(c.Name))
		}
	}
	return names
}
