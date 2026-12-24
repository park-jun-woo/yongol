//ff:func feature=generate type=util control=iteration dimension=1
//ff:what opResponses — 타입 이름 <Op><상태>(JSON)Response를 op별 응답 목록(상태 순)으로 묶는다
package generate

import (
	"regexp"
	"sort"
	"strconv"
)

var responseType = regexp.MustCompile(`^(\w+?)(\d{3})(JSON)?Response$`)

// opResponses groups the type names <Op><Status>JSONResponse (a JSON body)
// and <Op><Status>Response (no content) under their operation, in status
// order. Other response kinds (text, default, …) are not bridged.
func opResponses(ops, types []string) []apiOp {
	byName := map[string]*apiOp{}
	out := make([]apiOp, len(ops))
	for i, name := range ops {
		out[i].Name = name
		byName[name] = &out[i]
	}
	for _, t := range types {
		m := responseType.FindStringSubmatch(t)
		if m == nil || byName[m[1]] == nil {
			continue
		}
		status, _ := strconv.Atoi(m[2])
		op := byName[m[1]]
		op.Responses = append(op.Responses, apiResponse{Status: status, Type: t, Body: m[3] != ""})
	}
	for i := range out {
		sort.Slice(out[i].Responses, func(a, b int) bool { return out[i].Responses[a].Status < out[i].Responses[b].Status })
	}
	return out
}
