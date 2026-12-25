//ff:func feature=orchestrator type=test control=iteration dimension=1
//ff:what misplacedTangdown 구독 원문 예외 — 바로 위 Go 파일이 go:embed로 내장한 한국어 policy.Subscription 수신 단일 사안만 허용한다
package yongol

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSubscriptionResource(t *testing.T) {
	const (
		pkg  = "yongol/cli/custom/pkg/home/"
		spec = pkg + "subscriptions/decision.md"
		rule = "## tangdown:주제\n- 이 문서는 `policy` 의 `Subscription` 이다\n" +
			"## tangdown:참조\n- `비교` 는 `tangstd/expression` 에서 참조한다\n" +
			"## tangdown:규칙\n- `결정 요청` 은 {value: 맥락[\"payload\"][\"type\"], target: \"decision_required\"} 을 기준으로 하는 `비교`.`Equals` 쓰는 규칙이다\n" +
			"## tangdown:사안\n- `수신` 의 경우에\n  1. `결정 요청` 은 일반 규칙이다\n"
		english = "## tangdown:Subject\n- This document is `Subscription` of `policy`\n"
	)
	embed := func(path string) string {
		return "package home\n\nimport _ \"embed\"\n\n//go:embed " + path + "\nvar decisionRule string\n"
	}
	good := embed("subscriptions/decision.md")
	swap := func(from, to string) string {
		if !strings.Contains(rule, from) {
			t.Fatalf("rule has no %q", from)
		}
		return strings.Replace(rule, from, to, 1)
	}
	tests := []struct {
		name, goFile, goSrc, doc, src string
		ok                            bool
	}{
		{"내장한 구독 원문", pkg + "inbox.go", good, spec, rule, true},
		{"패턴 내장", pkg + "inbox.go", embed("subscriptions/*.md"), spec, rule, true},
		{"일반 마크다운", pkg + "inbox.go", good, spec, "# 메모\n", true},
		{"코드 블록 예시", pkg + "inbox.go", good, spec, "~~~markdown\n" + rule + "~~~\n", true},
		{"테스트 전용 내장", pkg + "inbox_test.go", good, spec, rule, false},
		{"승인 범위 밖 함수", pkg + "inbox.go", good, spec, swap("`Equals`", "`Other`"), false},
		{"Go 파일 없음", "", "", spec, rule, false},
		{"go:embed 없음", pkg + "inbox.go", "package home\n", spec, rule, false},
		{"다른 파일 내장", pkg + "inbox.go", embed("subscriptions/other.md"), spec, rule, false},
		{"두 단계 위에서 내장", "yongol/cli/custom/pkg/root.go", embed("home/subscriptions/decision.md"), spec, rule, false},
		{"subscriptions 안에서 내장", pkg + "subscriptions/inbox.go", embed("decision.md"), spec, rule, false},
		{"다른 패키지 주제", pkg + "inbox.go", good, spec, swap("`policy`", "`home`"), false},
		{"다른 이름 주제", pkg + "inbox.go", good, spec, swap("`Subscription`", "`Decision`"), false},
		{"수신 외 사안", pkg + "inbox.go", good, spec, swap("`수신`", "`발행`"), false},
		{"사안 둘", pkg + "inbox.go", good, spec, rule + "- `발행` 의 경우에\n  1. `결정 요청` 은 일반 규칙이다\n", false},
		{"사안 없음", pkg + "inbox.go", good, spec, rule[:strings.Index(rule, "## tangdown:사안")], false},
		{"업무", pkg + "inbox.go", good, spec, rule + "## tangdown:업무\n- `Subscription` 을 한다면\n  1. `비교`.`Run` 한다\n", false},
		{"시스템", pkg + "inbox.go", good, spec, rule + "## tangdown:시스템\n", false},
		{"내부", pkg + "inbox.go", good, spec, rule + "## tangdown:내부\n", false},
		{"영어 문서", pkg + "inbox.go", good, spec, english, false},
		{"subscriptions 밖", pkg + "inbox.go", embed("decision.md"), pkg + "decision.md", rule, false},
		{"custom/pkg 밖", "yongol/cli/misc/inbox.go", good, "yongol/cli/misc/subscriptions/decision.md", rule, false},
		{"specs 밖 pkg", "pkg/home/inbox.go", good, "pkg/home/subscriptions/decision.md", rule, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{tt.doc: tt.src}
			if tt.goFile != "" {
				files[tt.goFile] = tt.goSrc
			}
			root := writeTree(t, files)
			ds := misplacedTangdown(filepath.Join(root, "yongol"))
			if tt.ok {
				if len(ds) != 0 {
					t.Fatalf("want no diagnostics, got %v", ds)
				}
				return
			}
			if len(ds) == 0 || ds[0].Level != diagnostic.LevelCheck || ds[0].Pos.File != filepath.Join(root, tt.doc) {
				t.Fatalf("want check error at %s, got %v", tt.doc, ds)
			}
		})
	}
}
