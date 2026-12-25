//ff:type feature=cli type=model
//ff:what engineCode — TANGDOWN 엔진이 내고 용골이 그대로 전달하는 코드(TG)를 explain이 찾도록 한 항목. 이름과 문법서는 tangdown SSOT의 것이고, SSOT 목록(ssots)에는 없다
package cli

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// engineCode lets `yongl explain` find the codes of the TANGDOWN engine,
// which yongl tangdown check and yongl check pass on as they are. They are
// not in the tangdown codes.yaml, which holds yongol's own codes (YG), so
// `yongl tangdown codes` does not list them.
var engineCode = ssot{Name: "tangdown", Title: "TANGDOWN 엔진이 내는 진단", Prefixes: []string{"TG"}, Grammar: tangdown.Grammar, Codes: engineCodeInfos}
