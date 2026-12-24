//go:build ignore

// 지울 파일: FTL-011 은퇴(빈 desc는 FTV-008이 잡는다). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTL-011 — transaction: false인 op의 desc가 비면 lint(트랜잭션 없이 도는 까닭을 desc에 남긴다)
package features

import "fmt"

// ft36TransactionNoDesc finds an op with transaction: false and an empty
// desc. Running writes without a transaction is a decision the approver
// signs off, so the op's desc carries the reason.
func ft36TransactionNoDesc(doc *Document) []finding {
	var out []finding
	for _, r := range opRefs(doc) {
		if r.Op.Transaction != nil && !*r.Op.Transaction && r.Op.Desc == "" {
			out = append(out, finding{Path: r.Path + ".transaction", Message: fmt.Sprintf("op %q writes transaction: false but has no desc giving the reason", r.Op.OperationID), Advice: "Write in desc why the op runs its writes without a transaction"})
		}
	}
	return out
}
