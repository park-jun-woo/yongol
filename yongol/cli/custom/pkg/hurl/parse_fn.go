//ff:type feature=hurl type=parser
//ff:what parseFn — 파싱 함수 꼴(reader → 결과, 오류)
package hurl

// parseFn is the shape of every parse function the combinators take.
type parseFn[T any] func(r *reader) (T, *parseError)
