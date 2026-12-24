//ff:type feature=oapg type=model
//ff:what docSchema — app 문서와 그 components.schemas 이름의 짝(스키마를 가리키는 열쇠)
package oapg

import "github.com/park-jun-woo/yongol/pkg/openapi"

// docSchema names one components.schemas schema of one app document.
type docSchema struct {
	Doc  *openapi.Document
	Name string
}
