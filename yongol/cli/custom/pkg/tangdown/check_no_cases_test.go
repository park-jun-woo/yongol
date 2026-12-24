//ff:func feature=tangdown type=test control=sequence
//ff:what Check — 사안 절 없는 op 문서(조회 do와 response.JSON만 있는 업무)는 tangdown 패키지 검사와 프로파일 검사에서 진단이 없다
package tangdown

import (
	"path/filepath"
	"testing"
)

func TestCheckNoCases(t *testing.T) {
	specs := t.TempDir()
	infraWrite(t, filepath.Join(specs, ServicesDir, "post", "GetPost.md"), "# 게시글 보기\n\n"+
		"## tangdown:주제\n- 이 문서는 `post` 의 `GetPost` 이다\n\n"+
		"## tangdown:참조\n- `모델` 은 `yongol/model` 에서 참조한다\n"+
		"- `response` 는 `tangstd/response` 에서 참조한다\n\n"+
		"## tangdown:업무\n- `GetPost` 를 한다면\n"+
		"  1. {id: 맥락[\"request\"][\"id\"]} 로 `모델`.`PostFindByID` 해서 {result: 맥락[\"posts\"]} 에 쓴다\n"+
		"  2. {id: 맥락[\"posts\"][\"id\"], title: 맥락[\"posts\"][\"title\"]} 로 `response`.`JSON` 한다\n")
	set, diags := ParseDir(specs, "ko")
	if len(set.Docs) != 1 || len(diags) != 0 || len(set.Docs[0].AST.Cases) != 0 {
		t.Fatalf("docs %d, parse diags %v", len(set.Docs), diags)
	}
	if got := Check(set); len(got) != 0 {
		t.Errorf("check diags %v", got)
	}
}
