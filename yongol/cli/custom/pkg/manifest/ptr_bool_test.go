//ff:func feature=manifest type=test-helper control=sequence
//ff:what ptrBool — 시험에서 bool 포인터를 만든다
package manifest

func ptrBool(b bool) *bool { return &b }
