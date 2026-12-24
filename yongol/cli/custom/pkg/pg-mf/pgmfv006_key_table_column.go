//ff:func feature=pgmf type=rule control=iteration dimension=2
//ff:what PGMFV-006 — API 키 테이블에 필요한 열이 없거나 꼴이 다름(위치: table 키, 열마다 하나)
package pgmf

import "fmt"

// pgmfv006KeyTableColumn finds the columns of the API key table
// (api_key.table beside the user_table) the generated lookup cannot use
// (keyColumns).
func pgmfv006KeyTableColumn(in *input) []finding {
	if in.Auth.APIKey == nil {
		return nil
	}
	var out []finding
	pos := in.Source.At("backend.auth.api_key.table")
	for _, t := range in.KeyTables {
		for _, want := range keyColumns(in.Auth, in.UserTables) {
			c, ok := columnOf(t, want.Name)
			if ok && want.Fits(t, c) {
				continue
			}
			msg := fmt.Sprintf("API key table %s has no column %s", t.Name, want.Name)
			if ok {
				msg = fmt.Sprintf("column %s of API key table %s (%s) does not fit", want.Name, t.Name, c.RawType)
			}
			out = append(out, finding{Pos: pos, Message: msg + ": it must be " + want.Form, Advice: "Declare the column as " + want.Form})
		}
	}
	return out
}
