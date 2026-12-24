//ff:type feature=mopg type=model
//ff:what input — 규칙이 읽는 두 SSOT를 펼친 것(DB마다 DDL 테이블과 모델 쿼리)
package mopg

// input is what the rules read: every database that has both DDL tables
// and model queries, in database name order.
type input struct {
	DBs []database
}
