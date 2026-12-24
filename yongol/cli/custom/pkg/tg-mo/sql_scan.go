//ff:type feature=tgmo type=model
//ff:what sqlScan — 쿼리 파싱 트리를 훑은 결과(매개변수 자리의 묶임, 번호마다 나온 횟수, WITH·FROM 부분 쿼리·함수가 있는가)
package tgmo

// sqlScan is what one walk of a query's parse tree found: the uses of
// each parameter whose context says its type, how many times each
// parameter number occurs at all (Refs), and whether the query has a WITH
// member, a subquery or a function in FROM (Opaque: an unqualified column
// may then name something no DDL table holds).
type sqlScan struct {
	Uses   []paramUse
	Refs   map[int]int
	Opaque bool
}
