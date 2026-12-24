//ff:func feature=schema type=test control=sequence
//ff:what CodeInfos — codes.yaml의 살아 있는 상수를 schema·postgres(코드를 실제로 내는 dialect 파서)·yongol(DB 폴더 배치, DB 사이 쿼리 이름)·generate(생성은 DB 하나)가 모두 쓰고 코드 꼴 문자열 리터럴이 없다
package schema

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodeInfosUse(t *testing.T) {
	if errs := diagnostic.CheckCodeUse(CodeInfos(), ".", "../postgres", "../yongol", "../generate"); len(errs) != 0 {
		t.Errorf("code use: %v", errs)
	}
}
