//ff:type feature=cli type=model
//ff:what auditQuery — 모델 쿼리 하나와 그것이 도는 DB의 이름·DDL 테이블
package cli

import "github.com/park-jun-woo/yongol/pkg/schema"

// auditQuery is one model query with the database it runs on: the name of
// its folder and its DDL tables.
type auditQuery struct {
	Database string
	Tables   []schema.Table
	Query    *schema.Query
}
