//ff:func feature=style type=util control=iteration dimension=1
//ff:what sizedTokens — 크기 이름 키이고 px로 바꿀 수 있는 토큰만, 순위 순으로
package style

import (
	"cmp"
	"slices"
)

// sizedTokens keeps the tokens whose key is a size name and whose value
// converts to pixels, ordered by size rank (stable for equal ranks).
func sizedTokens(tokens []Token) []sizedToken {
	var out []sizedToken
	for _, t := range tokens {
		px, ok := toPx(t.Value)
		if r := sizeRank(t.Key); r >= 0 && ok {
			out = append(out, sizedToken{Token: t, rank: r, px: px})
		}
	}
	slices.SortStableFunc(out, func(a, b sizedToken) int { return cmp.Compare(a.rank, b.rank) })
	return out
}
