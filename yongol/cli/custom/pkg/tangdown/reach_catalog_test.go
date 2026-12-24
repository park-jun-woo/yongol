//ff:func feature=tangdown type=test-helper control=sequence
//ff:what reachCatalog — reachSet과 짝지을 features 카탈로그(contracts 상태, Close·Occupy·Stray op)
package tangdown

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// reachCatalog is the features catalog of reachSet: contracts moves
// contracted → occupied | ended and occupied → ended (next states of
// occupied as given), users has no states; feature contract has the ops
// Close (contracts RU) and Occupy (contracts U), feature other has Stray
// (contracts RU, users U). The state occupied is at features.yaml:5.
func reachCatalog(occupiedNext ...string) *features.Document {
	return &features.Document{
		Tables: map[string]features.Table{
			"contracts": {States: []features.State{{Name: "contracted", Next: []string{"occupied", "ended"}}, {Name: "occupied", Next: occupiedNext}, {Name: "ended"}}},
			"users":     {},
		},
		Features: []features.Feature{
			{ID: "contract", Ops: []features.Op{{OperationID: "Close", Data: map[string]features.CRUD{"contracts": "RU"}}, {OperationID: "Occupy", Data: map[string]features.CRUD{"contracts": "U"}}}},
			{ID: "other", Ops: []features.Op{{OperationID: "Stray", Data: map[string]features.CRUD{"contracts": "RU", "users": "U"}}}},
		},
		Source: &features.Source{File: "features.yaml", Positions: map[string]diagnostic.Pos{"tables.contracts.states.occupied": {File: "features.yaml", Line: 5, Col: 7}}},
	}
}
