//ff:type feature=cli type=model
//ff:what tsCode — 10번 SSOT TS(사용자 Go 코드 yongol/internal, 패키지 custom)의 코드를 explain·fix가 찾도록 한 항목. SSOT 명령 목록(ssots)에는 없다
package cli

import "github.com/tangine/tangcore/go/pkg/custom"

// tsCode lets `yongl explain` and codeFixes find the codes of the SSOT TS,
// the user Go code under yongol/internal (tangdown pkg/custom, TSP and TSV;
// custom.CodeInfos reads its codes.yaml).
// yongl check reads that code (ParseAll), but there is no `yongl ts`
// command yet, so it is not one of ssots and has no PATH, grammar or
// check here.
var tsCode = ssot{Name: "ts", Title: "yongol/internal/**/*.go — tangstd·커스텀 함수(Funcs 등록, Usage, 구현)", Prefixes: []string{"TS"}, Codes: custom.CodeInfos}
