//ff:type feature=features type=model
//ff:what Table — tables 항목 하나(GUI 표시 이름, has_many·belongs_to 관계, 상태 전이 구조)
package features

// Table is one entry of the tables section. Its key is the DDL table name,
// which people never see; Name is what the GUI shows instead.
//
// States is written as a mapping from each state to the states it can
// move to next ("판매중: [예약중]"). It is kept as a list in source order:
// the first state is where a new row starts (the initial state), and the
// GUI shows the states in the order they were written.
type Table struct {
	Name      string   `yaml:"name"`       // display name shown in the GUI (required)
	HasMany   []string `yaml:"has_many"`   // child tables (one-to-many)
	BelongsTo []string `yaml:"belongs_to"` // parent tables (many-to-one)
	States    []State  `yaml:"states"`     // state → next states, initial state first
}
