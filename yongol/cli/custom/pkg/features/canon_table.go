//ff:type feature=features type=model
//ff:what canonTable — 해시용으로 정규화한 테이블(키 포함, 목록은 정렬, 상태는 시작 상태 + 상태 → 정렬한 다음 상태, 빈 것은 생략)
package features

// canonTable is a table as it enters a hash: its key, its display name,
// its relation lists sorted (they are sets), its initial state and its
// transitions as state → sorted next states. The order the other states
// were written in is presentation and stays out; nil and empty alike are
// omitted, and a final state maps to [] whether written "[]" or null.
type canonTable struct {
	Key       string              `json:"key"`
	Name      string              `json:"name"`
	HasMany   []string            `json:"has_many,omitempty"`
	BelongsTo []string            `json:"belongs_to,omitempty"`
	Initial   string              `json:"initial,omitempty"`
	States    map[string][]string `json:"states,omitempty"`
}
