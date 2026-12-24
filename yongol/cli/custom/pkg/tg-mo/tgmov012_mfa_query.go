//ff:func feature=tgmo type=rule control=iteration dimension=1
//ff:what TGMOV-012 — yongol/mfa의 do를 부르는데 그 패키지가 쓰는 정해진 이름의 모델 쿼리가 없거나 종류·매개변수·결과의 꼴이 다름(위치: 처음 부른 함수)
package tgmo

import (
	"fmt"
	"strings"
)

// tgmov012MFAQuery finds the model queries of yongol/mfa (mfaQueries) that
// the project lacks or declares otherwise (mfaQueryProblem), at the first
// do of the app that calls the package. Without such a do nothing is
// judged.
func tgmov012MFAQuery(in *input) []finding {
	if len(in.MFA) == 0 {
		return nil
	}
	first := in.MFA[0]
	var out []finding
	for _, want := range mfaQueries {
		q := in.Queries[want.Name]
		problem := mfaQueryProblem(want, q, in.Tables[q])
		if problem == "" {
			continue
		}
		out = append(out, finding{
			Pos:     funcPos(first.Doc.Path, first.Exec),
			Message: fmt.Sprintf("%s needs the model query %s :%s with the parameters @%s, but %s", funcName(first.Exec), want.Name, want.Cmd, strings.Join(want.Params, ", @"), problem),
			Advice:  "Write the query in specs/dbs/<DB>/models as manifest GRAMMAR.md (backend.auth.mfa) gives it; only the table and column names are yours",
		})
	}
	return out
}
