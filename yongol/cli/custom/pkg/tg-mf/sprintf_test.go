//ff:func feature=tgmf type=test-helper control=sequence
//ff:what sprintf — 시험 원문 틀에 값 하나를 끼운다
package tgmf

import "fmt"

func sprintf(format, v string) string { return fmt.Sprintf(format, v) }
