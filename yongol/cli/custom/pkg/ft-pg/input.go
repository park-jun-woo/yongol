//ff:type feature=ftpg type=model
//ff:what input — 교차 규칙이 읽는 것(features 카탈로그, 이름 → 그 이름의 DDL 테이블들)
package ftpg

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/schema"
)

// input is what the rules read: the features catalog of one app and the
// DDL tables of every database by table name (a features tables key is a
// bare DDL table name; tables of the same name in several databases or
// schemas are all kept, in database name order).
type input struct {
	Features *features.Document
	Tables   map[string][]schema.Table
}
