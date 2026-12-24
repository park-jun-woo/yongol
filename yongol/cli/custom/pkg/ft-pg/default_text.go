//ff:func feature=ftpg type=util control=selection
//ff:what defaultText — 메시지용 DEFAULT 표기(없으면 "no DEFAULT")
package ftpg

import "github.com/park-jun-woo/yongol/pkg/schema"

// defaultText describes the DEFAULT of c for a message.
func defaultText(c schema.Column) string {
	if !c.HasDefault {
		return "no DEFAULT"
	}
	return "DEFAULT " + c.Default
}
