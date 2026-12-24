//ff:type feature=tgmo type=model
//ff:what caseScope — 폴더(TANGDOWN 패키지)마다 그 폴더의 파싱된 문서들
package tgmo

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// caseScope holds the parsed documents of a set by folder: the documents
// of one folder are one TANGDOWN package, so a case named without an alias
// is looked up among the documents of the caller's folder, and
// `별칭`.`사안` with alias .. among those of the parent folder (the
// resource documents of services/).
type caseScope map[string][]*tangdown.Document
