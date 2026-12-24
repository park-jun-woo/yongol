//ff:type feature=tangdown type=model
//ff:what catalogEntry — 문서와 짝지을 features 항목 하나(op나 구독 handle)
package tangdown

import "github.com/park-jun-woo/yongol/pkg/features"

// catalogEntry is one features entry that has a TANGDOWN document: an op or
// a topic handle, with its feature, its key path in the catalog (where a
// missing document is reported) and the entry itself (Op or Topic set).
type catalogEntry struct {
	Name    string
	What    string // "op" or "handle"
	Feature string
	Key     string
	Op      *features.Op
	Topic   *features.Topic
}
