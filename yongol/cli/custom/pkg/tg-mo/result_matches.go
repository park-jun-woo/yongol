//ff:func feature=tgmo type=util control=selection
//ff:what resultMatches — 결과 열 하나가 맥락 하위 키 sub에 쓰는 값 꼴들(embed·이름 없는 식은 모름, *는 펼침)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// resultMatches returns the value kinds result column c of q writes
// under the kebab-case key sub: none when its name differs, the
// starMatches of a * or t.*, valueUnknown for sqlc.embed(sub) and for an
// unnamed expression (its sqlc name is not known here), else the
// resultColumnValue.
func resultMatches(q *schema.Query, tables []schema.Table, c schema.ResultColumn, sub string, opaque bool) []valueKind {
	name := c.Alias
	if name == "" {
		name = c.Column
	}
	switch {
	case c.Embed && kebabName(c.Table) == sub:
		return []valueKind{valueUnknown}
	case c.Embed:
		return nil
	case c.Star:
		return starMatches(q, tables, c, sub, opaque)
	case name == "":
		return []valueKind{valueUnknown}
	case kebabName(name) != sub:
		return nil
	default:
		return []valueKind{resultColumnValue(q, tables, c, opaque)}
	}
}
