//ff:func feature=style type=util control=sequence
//ff:what textMetrics — 변형에 적용되는 글자 크기(px)와 굵기를 읽는다
package style

import "strconv"

func textMetrics(c Component, ctx string, tokens []Token) (float64, float64) {
	sizes, weights := tokenValues(tokens, "text"), tokenValues(tokens, "font-weight")
	su, ok := resolve(prefixed(c, "text-", sizes), ctx)
	if !ok {
		return 0, 400
	}
	px, _ := toPx(sizes[su.Base[len("text-"):]])
	weight := 400.0
	if wu, found := resolve(prefixed(c, "font-", weights), ctx); found {
		weight, _ = strconv.ParseFloat(weights[wu.Base[len("font-"):]], 64)
	}
	return px, weight
}
