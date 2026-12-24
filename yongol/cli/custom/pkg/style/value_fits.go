//ff:func feature=style type=util control=selection
//ff:what valueFits — 소문자 값이 값 꼴에 맞는가
package style

// valueFits reports whether the lowercase value v has the given form.
func valueFits(kind, v string) bool {
	switch kind {
	case kindColor:
		return isColor(v)
	case kindLength:
		return v == "0" || lengthRe.MatchString(v)
	case kindNumber:
		return numberRe.MatchString(v)
	case kindInteger:
		return integerRe.MatchString(v)
	case kindLeading:
		return numberRe.MatchString(v) || lengthRe.MatchString(v)
	case kindZoom:
		return numberRe.MatchString(v) || percentRe.MatchString(v)
	case kindRatio:
		return numberRe.MatchString(v) || ratioRe.MatchString(v)
	default:
		return v != ""
	}
}
