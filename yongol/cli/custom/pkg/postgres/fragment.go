//ff:type feature=postgres type=model
//ff:what fragment — 문장 하나가 테이블에 보태는 조각과 그 원문 요소들
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// fragment is what one statement contributes. For CREATE TABLE, delta is
// the new table (create is true); for ALTER TABLE, CREATE INDEX and INSERT
// it carries only the parts to append to the table named by its Schema and
// Name; for an unsupported statement it is nil. elems lists the source
// elements of the statement for annotation attachment.
type fragment struct {
	create bool
	delta  *schema.Table
	elems  []element
}
