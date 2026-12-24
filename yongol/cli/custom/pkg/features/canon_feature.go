//ff:type feature=features type=model
//ff:what canonFeature — 해시용으로 정규화한 feature(op는 op 순서로, data로 쓰는 테이블 정의 포함)
package features

// canonFeature is a feature as it enters its hash: its ops sorted by op
// (list order is presentation) and the definitions of the tables its ops'
// data names, sorted by key. A table's display name, relations and states
// are part of what the approver saw for this feature. Its topics, sorted
// by handle, are omitted when it subscribes to none, so locks approved
// before topics existed keep their hashes; their data tables join Tables.
type canonFeature struct {
	ID     string       `json:"id"`
	Name   string       `json:"name"`
	Desc   string       `json:"desc"`
	Ops    []canonOp    `json:"ops"`
	Tables []canonTable `json:"tables"`
	Topics []Topic      `json:"topics,omitempty"`
}
