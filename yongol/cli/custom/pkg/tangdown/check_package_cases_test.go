//ff:func feature=tangdown type=test control=sequence
//ff:what Check·CheckOps — feature 폴더의 사안 전용 문서와 같은 패키지 사안 공유(do 조건, 별칭 없는 판정)는 진단이 없고, 사안 전용 문서는 op 1:1 대상이 아니며 `..` 판정은 관문이 아니라 YGV-023, 처리기가 닿지 않는 자원 사안은 YGL-006
package tangdown

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
)

func TestCheckPackageCases(t *testing.T) {
	specs := t.TempDir()
	dir := filepath.Join(specs, ServicesDir, "post")
	see := "## tangdown:참조\n- `모델` 은 `yongol/model` 에서 참조한다\n" +
		"- `error` 는 `tangstd/errors` 에서 참조한다\n" +
		"- `response` 는 `tangstd/response` 에서 참조한다\n\n"
	// A cases-only document: no endpoint, no event, read rows the
	// operation documents wrote.
	infraWrite(t, filepath.Join(dir, "PostChecks.md"), "# 게시글 판정\n\n"+
		"## tangdown:주제\n- 이 문서는 `post` 의 `PostChecks` 이다\n\n"+
		"## tangdown:참조\n- `식` 은 `tangstd/expression` 에서 참조한다\n"+
		"- `정책` 은 `tangstd/policy` 에서 참조한다\n\n"+
		"## tangdown:규칙\n- `게시글 행 있음` 은 {value: 맥락[\"posts\"]} 을 기준으로 하는 `식`.`IsNotEmpty` 쓰는 규칙이다\n"+
		"- `작성자` 는 {user: 맥락[\"current-claim\"], user-id: 맥락[\"current-claim\"][\"id\"], resource-owner: 맥락[\"posts\"][\"author-id\"]} 을 기준으로 하는 `정책`.`IsOwner` 쓰는 규칙이다\n\n"+
		"## tangdown:사안\n- `게시글 확인` 의 경우에\n  1. `게시글 행 있음` 은 일반 규칙이다\n"+
		"- `작성자 확인` 의 경우에\n  1. `작성자` 는 일반 규칙이다\n")
	// A do condition naming a case of another document of the package.
	infraWrite(t, filepath.Join(dir, "GetPost.md"), "# 게시글 보기\n\n"+
		"## tangdown:주제\n- 이 문서는 `post` 의 `GetPost` 이다\n\n"+see+
		"## tangdown:업무\n- `GetPost` 를 한다면\n"+
		"  1. {id: 맥락[\"request\"][\"id\"]} 로 `모델`.`PostFindByID` 해서 {result: 맥락[\"posts\"]} 에 쓴다\n"+
		"  2. `게시글 확인` 이 아니면 {code: 404, message: \"Post not found\"} 로 `error`.`Response` 한다\n"+
		"  3. {id: 맥락[\"posts\"][\"id\"]} 로 `response`.`JSON` 한다\n")
	// A case judging a case of another document of the package (no alias).
	infraWrite(t, filepath.Join(dir, "DeletePost.md"), "# 게시글 지우기\n\n"+
		"## tangdown:주제\n- 이 문서는 `post` 의 `DeletePost` 이다\n\n"+see+
		"## tangdown:사안\n- `삭제 확인` 의 경우에\n  1. `있음` 은 `게시글 확인` 판정 쓰는 일반 규칙이다\n"+
		"- `삭제 권한 확인` 의 경우에\n  1. `작성자임` 은 `작성자 확인` 판정 쓰는 일반 규칙이다\n\n"+
		"## tangdown:업무\n- `DeletePost` 를 한다면\n"+
		"  1. {id: 맥락[\"request\"][\"id\"]} 로 `모델`.`PostFindByID` 해서 {result: 맥락[\"posts\"]} 에 쓴다\n"+
		"  2. `삭제 확인` 이 아니면 {code: 404, message: \"Post not found\"} 로 `error`.`Response` 한다\n"+
		"  3. `삭제 권한 확인` 이 아니면 {code: 403, message: \"Forbidden\"} 로 `error`.`Response` 한다\n  4. {id: 맥락[\"posts\"][\"id\"]} 로 `모델`.`PostDelete` 한다\n")
	set, diags := ParseDir(specs, "ko")
	if len(set.Docs) != 3 || len(diags) != 0 {
		t.Fatalf("docs %d, parse diags %v", len(set.Docs), diags)
	}
	if got := Check(set); len(got) != 0 {
		t.Errorf("check diags %v", got)
	}
	// A resource case judged through .. in a cases-only document is no
	// gate: it has no rejection (YGV-023).
	infraWrite(t, filepath.Join(specs, ServicesDir, "posts.md"), "# 게시글\n\n## tangdown:주제\n- 이 문서는 `services` 의 `posts` 이다\n\n"+
		"## tangdown:참조\n- `식` 은 `tangstd/expression` 에서 참조한다\n\n"+
		"## tangdown:규칙\n- `행 있음` 은 {value: 맥락[\"posts\"]} 을 기준으로 하는 `식`.`IsNotEmpty` 쓰는 규칙이다\n\n## tangdown:사안\n- `게시글 있음` 의 경우에\n  1. `행 있음` 은 일반 규칙이다\n")
	infraWrite(t, filepath.Join(specs, ServicesDir, "note", "NoteChecks.md"), "# 메모 판정\n\n## tangdown:주제\n- 이 문서는 `note` 의 `NoteChecks` 이다\n\n"+
		"## tangdown:참조\n- `게시글` 은 `..` 에서 참조한다\n\n## tangdown:사안\n- `메모 확인` 의 경우에\n  1. `있음` 은 `게시글`.`게시글 있음` 판정 쓰는 일반 규칙이다\n")
	set, _ = ParseDir(specs, "ko")
	if got := Check(set); len(got) != 0 {
		t.Errorf("gate in a cases-only document: %v", got)
	}
	f := &features.Document{Features: []features.Feature{{ID: "post", Ops: []features.Op{{OperationID: "GetPost"}, {OperationID: "DeletePost"}}}}}
	// 게시글 있음 is reached only through NoteChecks, which no endpoint
	// judges: an unused resource case (YGL-006).
	if got := CheckOps(set, f); len(got) != 1 || got[0].Code != CodeUnusedCase || filepath.Base(got[0].Pos.File) != "posts.md" {
		t.Errorf("ops diags %v", got)
	}
}
