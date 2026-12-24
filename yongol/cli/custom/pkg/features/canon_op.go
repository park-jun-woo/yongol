//ff:type feature=features type=model
//ff:what canonOp — 해시용으로 정규화한 op(data는 키 순서로, 빈 data·없는 transaction·publish는 생략)
package features

// canonOp is an op as it enters a hash. encoding/json writes Data in key
// order; a missing and an empty data are both omitted. Transaction is
// omitted when the op has no transaction key, so locks approved before
// the key existed keep their hashes; so is Publish when the op publishes
// nothing (sorted by topic: list order is presentation). Paths is there
// only when path is written as a list, and Path is then empty (canonPath).
type canonOp struct {
	Op          string            `json:"op"`
	Path        string            `json:"path"`
	Paths       []string          `json:"paths,omitempty"`
	Desc        string            `json:"desc"`
	Data        map[string]CRUD   `json:"data,omitempty"`
	Public      bool              `json:"public"`
	Transaction *bool             `json:"transaction,omitempty"`
	Publish     []Publish         `json:"publish,omitempty"`
	Diagnostics []DiagnosticEntry `json:"diagnostics,omitempty"`
}
