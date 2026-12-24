//ff:func feature=cli type=command control=iteration dimension=1
//ff:what printHelp — yongl 개요: 명령, check의 선택 사항, SSOT 목록, 출력, 종료 코드
package cli

import (
	"fmt"
	"io"
)

// printHelp prints the overview of yongl.
func printHelp(w io.Writer) {
	fmt.Fprint(w, `yongl — yongol SSOT를 하나씩 또는 명세 전체로 검사하고, 문법·진단 코드를 보여 주고, 명세에서 코드를 생성한다

사용법:
  권장 경로 예시  yongl check yongol  /  yongl gen yongol artifacts
  yongl init [PROJECT_DIR]           현재 또는 지정한 프로젝트 폴더에 OpenCLI 명세 yongol/을 새로 만든다
  yongl check [--json] PATH          명세 폴더(manifest.yaml이 있는 폴더) 전체: 모든 SSOT와
                                     사용자 코드(internal/)를 읽어 SSOT마다 단독 검사, 그 뒤 양쪽에
                                     check 진단이 없는 SSOT 짝마다 교차 검사
  yongl gen SPECS ARTS [--out FILE] SPECS를 yongl check처럼(Tailwind CLI는 $YONGOL_TAILWIND_CLI, DB가 둘 이상이면 PGV-006도)
                                     검사하고 진단이 하나도 없으면(lint도) 기존 ARTS를 지운 뒤 생성
                                     --out은 생성된 진단 매뉴얼이 하나일 때 지정한 파일에도 저장
                                     (SPECS와 겹치거나 다른 파일이 섞인 ARTS는 거부. 전용 출력 폴더 사용)
                                     (사용자 코드·Hurl 복사, manifest backend.module이 있으면 Go
                                     백엔드 — 기본 Gin, backend.controller가 opencli면 Cobra), 백엔드가 생기면 그 폴더에서 go mod tidy
  yongl import OPENAPI OUT           OpenAPI 3 문서(파일·http(s) URL)의 operation마다 TANGDOWN do를
                                     OUT(보통 yongol/internal/<이름>)에 Go 패키지로 생성(Funcs 포함)
  yongl <SSOT> check [--json] PATH   SSOT 하나를 파싱·단독 검사(교차 검사 아님)
  yongl <SSOT> help                  그 SSOT의 명령, PATH, 선택 사항
  yongl <SSOT> grammar               그 SSOT의 문법서
  yongl <SSOT> codes                 그 SSOT의 진단 코드(코드, 수준, 한 줄 요약)
  yongl explain <CODE>               진단 코드 하나의 뜻, 예시, 고치는 법
  yongl help                         이 개요

`)
	fmt.Fprintf(w, `check의 선택 사항(PATH 앞뒤 어디든):
  --json            진단을 JSON 배열로
  --tailwind CLI    Tailwind CSS v4 CLI로 style 시트를 빌드해 @apply 유틸리티를 확인(yongl check와
                    yongl style check만. 기본 $%s, 없으면 CSL-007)

SSOT:
`, tailwindEnv)
	for _, s := range ssots {
		fmt.Fprintf(w, "  %-9s %s\n", s.Name, s.Title)
	}
	fmt.Fprint(w, `
check 출력: 진단마다 한 줄, 그 아래 "  fix: 고치는 법"(진단의 제안, 없으면 그 코드의 고치는 법)과
근거마다 "  basis: …", 끝에 "check n, lint m". 사용법 오류(YGC)는 요약 줄 없이 같은 꼴로 stderr에.

종료 코드: 0 = check 진단 없음(lint만 있어도 0), 1 = check 진단 있음(읽을 수 없는 PATH도
그 SSOT의 읽기 진단이라 1), gen 거부(lint 포함)·실패, import 실패, 2 = 사용법 오류(모르는 SSOT·명령·코드,
잘못된 선택 사항, 인자 수가 틀림).
`)
}
