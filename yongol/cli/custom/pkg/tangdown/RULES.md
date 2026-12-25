# 용골의 TANGDOWN 검사 범위

TANGDOWN 문법과 논증은 TANGDOWN 엔진에서 검사한다. 용골은 앱의 서비스 경계와 다른 명세에 연결되는 계약을 검사한다. 현재 진단 목록은 codes.yaml을 따른다.

| 검사 | 범위 |
|---|---|
| ParseDir | 앱 services/ 아래의 Markdown을 manifest 언어로 파싱 |
| CheckDocument | 상대 참조의 services/ 이탈 방지 |
| Check | 문서 경계와 패키지별 TANGDOWN 검사. TGP·TGV·TGL 진단 유지 |
| CheckOps | features에 선언된 업무·처리기·실행 진단과 상태 전이 대조 |
| CheckFuncs | 프로젝트에서 연결한 사용자 함수의 등록과 입출력 대조 |

## 과거 프로파일 설계 기록

아래는 이전 버전의 규칙과 도입 배경이다. 현행 검사 기준으로 사용하지 않는다.

# tangdown 규칙 목록 (설계 문서)

이 문서가 `pkg/tangdown`의 진단 체계·규칙 구현·추출 모델의 설계 문서다. 진단 코드 목록(요약·옛 코드·설명)의 SSOT는 `codes.yaml`, 문서 작성 문법서는 `GRAMMAR.md`. 프로파일 설계 문서 `PROFILE.md`는 사용자 결정이 하나도 없어 지웠다(2026-12-04). 이 패키지의 프로파일 규칙(YGP·YGV)은 대부분 에이전트가 임의로 정한 것이고, TANGDOWN 문법은 실제 구현을 하면서 사용자가 정한다. 사용자 결정(2026-12-05, tangdown v0.1.0 이행)은 GRAMMAR.md 머리에 모았다: op 문서 하나 = 업무 하나와 features op 1:1(YGV-013, YGV-033), 예약 맥락 루트와 kebab-case 키(YGV-028, YGV-029, YGV-032), 행 키, 거절 = tangstd `errors.Response`(YGV-022 은퇴, YGV-023·YGV-024 개편 — YGV-024는 뒤에 은퇴), R2 Funcs(YGV-034, custom TSV-007~010), 응답 = tangstd `response` do(정의 `응답`과 YGV-025 지움). 사용자 승인(2026-12-05, nisabit 이행)은 아래 "공유 사안·관문 완화" 표에, 조건식 규칙 철거와 권한 이름 꼴 없앰(2026-12-05, 사용자 결정)은 "조건식 규칙 철거·권한 이름 꼴 없앰" 표에 있다.

## API

| 이름 | 하는 일 |
|---|---|
| `Parse(path, src, kind, locale)` | 원문을 tangdown `codec/ko`·`codec/en`으로 파싱 → `*Document`(AST, 원문, 주제 줄). tangdown 오류는 `diag.FromError`로 받은 tangdown 코드 `TGP-NNN`·줄·열 그대로. 모르는 locale은 YGP-004 |
| `ParseFile(path, kind)` | 읽고 `Parse`. 못 읽으면 YGP-001 |
| `ParseDir(specsDir)` | `<specs>/services` 아래 전부(경로 순). 파일명으로 종류를 정한다. 배치 밖은 YGP-002, tangdown 절 없는 md는 YGP-003, `services` 없으면 빈 `Set` |
| `CheckDocument(doc)` | 단독 규칙(YGV-001~YGV-029, YGV-032, YGV-034의 tangstd 및 `tangdown/check` 몫, YGV-035, YGV-040·YGV-041, lint YGL-002; 은퇴 YGV-003·012·014·017·022·024·026·027·YGL-003과 지운 YGV-025 빼고), 위치 순 |
| `Check(set)` | 모든 문서 `CheckDocument` + tangdown 패키지 검사(`registry.DiagnosePackage`를 services와 feature 폴더마다 한 번: tangdown 코드 `TGV-NNN`·`TGL-NNN` 그대로) + 폴더 사이 규칙(YGV-031) + 아무도 읽지 않는 do 출력(YGL-001, lint), 위치 순 |
| `Set.Transitions()` | 자원 문서의 전이(표, 상태 열, from, to, 위치) |
| `CheckOps(set, features)` | features op ↔ op 문서(업무) 1:1과 op별 실행 진단 ↔ 사안 판정·출력 대조(YGV-033), 상태 간선 ↔ 전이 사안(YGV-042), 쓰지 않는 전이(lint YGL-004), 쓰지 않는 전이 밖 자원 사안(lint YGL-006). `yongl check`만 부른다 |
| `CheckFuncs(set, custom packages)` | `internal/<경로>` 참조 ↔ 그 패키지 `Funcs`(R2, YGV-034), `out:`이 있는 함수를 출력 없이 부르는 do(lint YGL-005). `yongl check`만 부른다 |
| `Set.Checks()` | 흐름 문서가 자원 사안을 쓰는 곳: 다른 문서 판정 노드와 do 조건 `` `별칭`.`사안` ``(op, 사안·노드 — do 조건이면 빈 값, 표 = `..` 패키지에서 그 사안을 선언한 자원 문서, 대상, 전이/빈 값 일반 공유 판정, from/to) — 전이 라벨 |
| `Set.References()` | 맥락 경로(루트·단계, 자리: rule/ground/requires/argument, 주인, 위치) |
| `Set.HostRefs()` | host 함수 참조(별칭, 참조 경로, 이름, 종류 rule/do; do는 업무·내부 do 문장) — Registry 키 `<경로>.<이름>` |
| `CodeInfos()` | 진단 코드 전부(`codes.yaml`: 요약, 옛 코드, 설명, 예, 고치는 법). `yongl tangdown codes`, `yongl explain <코드>`가 읽는다 |
| `Grammar` | `GRAMMAR.md`(문서 작성 문법서). `yongl tangdown grammar`가 출력한다 |

`Fullstack.Services *tangdown.Set`이 레거시 `ServiceFuncs`(SSaC), `StateDiagrams`(Mermaid), `ParsedPolicies`(Rego) 세 필드를 대신한다.

## 진단 체계

진단 코드는 `<두 글자><P|V|L|C>-<세 자리>`다(P 파싱·V 검증은 check, L 린트는 lint, C CLI(yongl 명령줄)는 check). 이 패키지는 두 글자를 둘 쓰고 C 코드는 없다.

- **YG** = yongol 자체다. 이 패키지는 TANGDOWN **프로파일 규칙**(`YGP`·`YGV`·`YGL`)을 쓰고, `YGC`는 yongl 명령줄(`pkg/cli`)이다. 파싱 `YGP-*`, 프로파일 규칙 `YGV-*`, 프로파일 lint `YGL-*`(YGL-001~YGL-006, 2026-12-11부터; YGL-003은 같은 날 은퇴, YGL-005·YGL-006은 2026-12-12).
- **TG** = TANGDOWN 엔진(tangdown 라이브러리)의 진단. tangdown가 규칙별 코드 `TGP-NNN`·`TGV-NNN`·`TGL-NNN`을 내고(`pkg/diag`, R6 해결) yongol은 코드·문구를 그대로 전달한다. 이 코드들은 yongol `codes.yaml`에 없고 설명은 tangdown 저장소 `DIAGNOSTICS.ko.md`에 있다. `yongl explain`은 `pkg/cli/engine_codes.yaml`에 적은 TGV-027만 설명한다.

| 출처 | 코드 | 단계 | 수준 | 문구 |
|---|---|---|---|---|
| tangdown `codec/ko`·`codec/en` Encode 오류(`diag.FromError`) | `TGP-NNN` | parse | check | tangdown 코드·줄·열·문구 그대로 |
| tangdown 패키지 검사 `registry.DiagnosePackage` 오류 | `TGV-NNN` | validate | check | tangdown 코드·줄·문구 그대로 |
| tangdown 패키지 검사 경고 | `TGL-NNN` | validate | lint | 같음 |
| yongol 파싱 | `YGP-001`~`YGP-004` | parse | check | |
| yongol 프로파일 | `YGV-001`~`YGV-042`(은퇴 003·012·014·017·022·024·026·027·030, 지운 번호 025) | validate | check | |
| yongol 프로파일 lint | `YGL-001`~`YGL-006`(YGL-003 은퇴) | validate | lint | |

- tangdown 진단은 `diag.Diagnostic`(코드, 심각도, 경로, 줄·열, 문구)이다. 파서 오류는 `diag.FromError`로 꺼내고(코드 없는 오류는 YGP-004 하나), 패키지 검사는 `diag.List`를 바로 준다. 심각도 warning은 lint, error는 check다.
- **패키지 검사**: 디렉터리 하나가 TANGDOWN 패키지 하나다. `Check`가 파싱된 문서가 있는 디렉터리(services, feature 폴더마다)에 `registry.DiagnosePackage`를 한 번씩 돌린다. tangdown의 문서 하나 검사(`validate.Diagnose`)는 따로 돌리지 않는다(패키지 검사가 문서마다 같은 검사를 패키지를 알고 돈다) — 그래서 한 진단이 두 번 나오지 않는다. 패키지 검사는 파일을 다시 읽어 그 머리 언어로 파싱하므로, 그 TGP와 yongol이 manifest 언어로 못 파싱한 문서의 진단은 버린다(yongol `Parse`가 이미 알렸다).
- 위치: tangdown AST의 원문 범위(`ast.Span`, tangdown 74bffa7 R4)를 쓴다. 진단의 시작(`Pos`)과 끝(`End`, 배타, 줄·열만)은 문제가 된 부분의 범위다: 이름(`NameSpan`), 참조(`Ref.Span`), 참조 경로(`PackageSpan`), 필수 필드(`FieldSpan`), do 인자·출력 이름(`DoArg.NameSpan`·`DoOutput.NameSpan`), do 조건(`Exec.CondSpan`), 주제의 문서 이름(`SubjectNameSpan`)·주제 문장(`SubjectSpan`), 그 밖에는 문장 전체(`Line`·`Col`·`EndLine`·`EndCol`). 맥락·host 참조에서 나온 진단은 시작만 있다(끝 0). tangdown 진단은 tangdown의 `Pos`·`End` 그대로. 열은 바이트(`diagnostic.ByteCol`과 같은 단위)이고, 범위를 모르면(프로그램이 만든 AST) **그 줄의 첫 비공백 바이트**다. 주제 위치의 블록 오프셋 계산(`subjectLine`)은 은퇴했다.
- 파싱이 실패한 문서(AST nil)에는 검사를 돌리지 않는다.

## 코드 목록

진단 코드 목록의 SSOT는 `codes.yaml`이다(코드, Go 상수 이름, 요약, 옛 코드·레거시 규칙, 설명, 틀린 예·바른 예, 고치는 법). 상수는 `diagnostic.GenerateCodes`로 `codes_gen.go`에 만든다. 목록은 `yongl tangdown codes`, 한 코드는 `yongl explain <코드>`로 본다. 옛 코드(`TG-P01`, `TG-01`…`TG-36`, `TANGDOWN-PARSE` 등)는 각 코드의 `legacy`에 있다(2026-12-04 규격 통일. 빈 옛 번호 TG-18·19, TG-27~29는 원래 없었고 새 번호는 빈칸 없이 옛 순서대로 매겼다).

| 묶음 | 코드 | 어디서 |
|---|---|---|
| 엔진 전달 | tangdown `TGP-NNN`·`TGV-NNN`·`TGL-NNN`(codes.yaml에 없음) | `Parse`(`tangdownDiags`)·`Check`(`packageDiags`) |
| 파싱 | `YGP-001`~`YGP-004` | `ParseFile`·`ParseDir`·`Parse` |
| 단독 규칙 | `YGV-001`~`YGV-029`, `YGV-032`, `YGV-034`(tangstd 및 `tangdown/check`), `YGV-035`, `YGV-040`, `YGV-041`, `YGL-002` | 규칙 표 `rules.go`(코드, 탐지 함수). 수준은 코드 글자에서(`diagnostic.CodeLevel`) |
| 문서 사이 규칙 | `YGV-031`(다른 폴더 사이; 한 폴더 안은 tangdown TGV-031), `YGL-001`(같은 폴더 문서·자원 문서가 읽는 키를 모아 본다) | `Check` |
| 교차 규칙 | `YGV-033`·`YGV-036`~`YGV-039`·`YGV-042`·`YGL-004`·`YGL-006`(features), `YGV-034`·`YGL-005`(yongol/internal) | `CheckOps`, `CheckFuncs` — `yongl check`의 `checkAll`이 양쪽 SSOT가 깨끗할 때 부른다 |
| 은퇴 | `YGV-003`, `YGV-012`, `YGV-014`, `YGV-017`, `YGV-022`, `YGV-024`, `YGV-026`, `YGV-027`, `YGV-030` | 없음(codes.yaml `retired: true`, 상수·규칙 없음, 규칙 파일은 `//go:build ignore`로 막고 지울 대상) |
| 지움 | `YGV-025` | codes.yaml에 없는 빈 번호(릴리스한 적 없어 은퇴 표기 없이 지우고, 번호는 다시 매기지 않는다. `TestCodeInfos`의 번호 연속 검사가 이 번호만 건너뛴다) |

YGV-003은 2026-12-15에 은퇴했다. OpenAPI와 OpenCLI 모두 명시적인 반박 강도를 허용한다.

### tangdown v0.1.0 이행(2026-12-05)에서 바뀐 규칙

| 코드 | 바뀜 | 이유 |
|---|---|---|
| YGV-005 | 업무·내부 do 문장의 확신 게이트 | 사안에 do가 없다 |
| YGV-012 | 은퇴 | 사안 안 실행은 tangdown가 TGP로 거부 |
| YGV-013 | op 문서 = 업무 하나(이름 = 주제) + 내부 없음, 이벤트 문서 = `발생 시` 하나 + 업무 없음. `진행한다` 하나 조건 뺌(이벤트 문서는 E21에서 처리기 문서로 바뀜) | 사용자 결정, `진행한다`·`판정한다` 없어짐 |
| YGV-015 | 전이 규칙 경로 루트가 행 키(`rowKey`, 테이블 키의 kebab 꼴) | 사용자 결정(행 키, kebab) |
| YGV-018 | do 참조를 업무·내부 본문에서 모은다 | 사안에 do가 없다 |
| YGV-020 | `yongol/reject`·`yongol/flow` 내장 없앰 | 거절 = `errors.Response`, 단계 사슬 없음 |
| YGV-021 | 값 호출(`의 결과`) 거부, model은 do만(undo 없음) | 값 호출 deprecated, Funcs에 value 꼴 없음 |
| YGV-022 | 은퇴 | 거절이 반박 노드에 붙지 않는다 |
| YGV-023 | 다른 문서 판정 = 관문 사안의 일반 규칙(같은 종류만), 그 사안이 아니면 403(권한)·409(전이) `error`.`Response` | 사용자 결정(거절 = errors.Response) |
| YGV-024 | code 403 거절은 권한 관문 사안의 부정 조건(뒤에 은퇴, 아래 표) | 같음 |
| YGV-025 | 응답 목록만(뒤에 지움, 아래) | do 바인딩 없어짐 |
| YGV-026, YGV-027 | 은퇴 | do 인자·출력이 do 문장에 있다 |
| YGV-028 | 예약 이름 `current-claim`·`request`·`query`·`client`·`message` | 사용자 결정 |
| YGV-029 | 루트 어휘: 예약 루트, 행 키(자원), do 출력 키(흐름); do 인자 맥락 참조도 본다. 업무가 있는 문서의 do 인자는 tangdown TGV-041에 넘긴다(2026-12-11, 같은 자리 중복 제거) | 사용자 결정 |
| YGV-032 | 새로: 맥락 키·do 인자·출력 이름·규칙 경로 단계가 소문자 kebab-case | 사용자 결정 |
| YGV-033 | 새로: features op ↔ op 문서 1:1 | 사용자 결정 |
| YGV-034 | 새로: 부르는 함수가 그 패키지 `Funcs`에 있고 종류·in/out 이름이 맞다(R2) | 사용자 결정 |

### 조건식 규칙 철거·권한 이름 꼴 없앰(2026-12-05)

tangdown 1f9ccca·d046e7b가 조건식 규칙(`` <조건> `n` 이다 ``, 비교·논리·`의` 경로·한정사·값 호출·호스트 술어)을 걷어냈다(입력은 TGP-020). 판정은 세 층: 원자 판정 = 규칙 함수(tangstd `policy`·`expression`·`state` 등), 조합 = 사안(근거·반박·예외·무효다·`판정`), 결론 = evaluate(yongol은 이진: 판정값 > 0이면 성립). do 조건이 `` `별칭`.`사안` ``(다른 TANGDOWN 패키지의 사안)을 받는다. 사용자 결정: 자원 사안 이름 끝 `권한`에 뜻을 두지 않는다(권한 판정은 `policy` 규칙), 전이 이름 꼴 `A → B`는 그대로, 403 거절은 권한 관문에 묶이지 않는다.

| 코드·자리 | 바뀜 | 근거 |
|---|---|---|
| YGV-015 | 전이 사안의 유일한 일반 규칙이 from 상태 꼴 **호스트 규칙**이어야 한다: `state`.`IsCurrentState` {from: "A", current-state: 맥락["<행 키>"]["<열>"]} 또는 `expression`.`Equals` {value: 맥락["<행 키>"]["<열>"], target: "A"}(별칭은 그 import 경로의 아무 참조 별칭). 옛 꼴의 `그리고` 항은 사안의 예외 규칙으로 옮긴다 | 조건식이 없어져 비교를 볼 자리가 규칙 함수와 인자뿐이다. `IsCurrentState`가 전이 판정의 정본이고, `Equals`는 같은 의미의 원자 판정이라 둘 다 받는다(에이전트 설계) |
| YGV-016 | 바뀌지 않음(YGV-015가 찾은 열을 그대로 본다) | — |
| YGV-017 | 은퇴(codes.yaml `retired`, `tg17PermissionRule`·`isPermissionName`은 `//go:build ignore`) | **(a)를 골랐다.** 대상인 "권한 사안"이 이름 꼴로만 정해졌는데 그 꼴을 없앴다. (b) "`policy` 규칙을 쓰는 사안"으로 바꾸면 일반 규칙 없는 사안은 권한이든 아니든 늘 불성립이라 권한에 고유한 검사가 아니고, `policy` 규칙을 반박·예외로만 쓰는 사안(차단 IP 등)도 정상이다 |
| YGV-021 | 값 호출(`의 결과`) 부분을 없앰(`HostValue` 종류 삭제). 모델 함수는 do만·한 함수 한 종류는 그대로 | 값 호출은 tangdown가 TGP-020으로 거부한다 |
| YGV-023 | 권한 관문(403) 부분 은퇴: 관문 종류는 전이(400 또는 409)와 일반 공유 판정(아무 상태)만. 새로 do 조건 `` `별칭`.`사안` ``도 관문으로 본다 — 흐름 문서에서, `..` 별칭으로, 거절의 부정 조건(`이 아니면`)으로만, 전이는 400 또는 409 | **권한 부분은 (a).** (b) "`policy` 규칙을 쓰는 사안 = 403"이면 `IsRateLimited`(429)·`IsIPInList`처럼 403이 아닌 `policy` 판정도 403에 묶이고, 사용자 결정 "403 거절은 권한 관문에 묶이지 않는다"와도 어긋난다. do 조건 별칭은 tangdown가 새로 받은 꼴이라 관문 패턴의 다른 꼴로 같은 제한을 건다(에이전트 설계: 자원 사안을 쓰는 자리는 관문뿐) |
| YGV-029·YGV-032 | 규칙의 맥락 경로 = 규칙 인자 블록 `{…}`의 최상위 맥락 참조(do 인자와 같게, 중첩 값 안은 보지 않음) | 조건식 경로가 없어졌다. 규칙 함수가 읽는 값은 인자로만 들어간다 |
| YGV-018·YGV-034 | 조건식 안 호출(`참이면`, `의 결과`)을 host 참조로 모으던 것을 없앰 | 그 꼴이 없다 |
| `Set.Checks()` | do 조건 `` `별칭`.`사안` ``도 CheckRef(사안·노드 빈 값)로 낸다 | 전이 라벨 교차 검사가 관문 사안 없이 쓴 전이도 봐야 한다 |
| `CaseKind` | `CasePermission` 없앰. 종류는 전이와 일반 공유 판정(빈 값) | 사용자 결정 |
| 은퇴 파일(지울 대상) | `flatten_expr.go`·`flatten_exprs.go`·`expr_operands.go`·`exists_binders.go`·`document_cond_host_refs.go`, `is_permission_name.go`·`tg17_permission_rule.go`와 각 `_test.go` | `//go:build ignore`, 사용자 허가를 받아 뺀다 |
| 생성기 | 바뀌지 않음: 조건식 전용 일은 tangdown gen이 하던 보조 함수였고 tangdown가 걷어냈다. yongl gen은 참조 별칭을 import로 넘기고(tangstd `policy`·`expression`·`state`는 Go import 경로 그대로), do 조건 `` `별칭`.`사안` ``은 tangdown gen이 그 패키지 사안 판정으로 부른다 | tangdown `pkg/gen` |

### 공유 사안·관문 완화(2026-12-05, 사용자 승인)

| 코드 | 바뀜 | 이유 |
|---|---|---|
| YGV-014 | 은퇴 | 공유 사안 문서(자원 문서)가 권한·전이 말고 일반 공유 판정(`세션 있음` 등)도 받는다(B2) |
| YGV-023 | 관문 사안의 종류에 일반 공유 판정을 더함: 한 관문 사안의 일반 규칙은 한 종류(권한·전이·일반)만, 권한은 403·전이는 400 또는 409·일반은 아무 상태로 거절 | 같음(B2) |
| YGV-024 | 은퇴 | 403 거절을 권한 관문으로 묶지 않는다: 전제(재인증 증명 없음 등)도 403으로 거절한다. 권한 관문이 403으로 거절하는 것은 YGV-023이 본다(B9; 그 권한 부분도 뒤에 은퇴, 위 표) |
| YGV-020, YGV-021 | yongol 내장 `yongol/queue`·`yongol/auth`를 없앰(내장은 `yongol/model`만). 발행·인증은 tangine `…/go/pkg/queue`·`…/go/pkg/auth`를 Go import 경로로 참조. YGV-021은 내장 이름·종류 고정 목록을 더는 보지 않는다 | B6 |
| YGV-034 | 문서 하나 검사가 tangine errors 말고 queue `Funcs`(링크한 v0.10.0, `tangineFuncs`)도 대조. tangine auth는 아직 대조하지 않는다: v0.10.0 `auth.Funcs`에 nisabit이 부르는 `NewOpaqueToken`이 없다(tangine 로컬 작업 트리에만 있음) | B6 |

### TANGDOWN 패키지 이행(2026-12-05, 사용자 승인)

tangdown 주제가 `` 이 문서는 `p` 의 `d` 이다 ``(패키지·문서)로 바뀌고 디렉터리 하나가 TANGDOWN 패키지가 됐다(tangdown `TANGEUL.ko.md` §주제·§참조).

| 코드 | 바뀜 | 이유 |
|---|---|---|
| TGP·TGV·TGL | 번호 없는 임시 코드를 없애고 tangdown 코드(`TGP-NNN`·`TGV-NNN`·`TGL-NNN`)를 그대로 전달 | tangdown `pkg/diag`(R6 해결) |
| YGP-004 | 새로: 모르는 locale(옛 TGP 몫), 코드 없는 codec 오류 | yongol이 내는 진단이라 tangdown 코드를 쓸 수 없다 |
| YGV-001, YGV-002 | 주제의 문서 이름 `d`(AST `Subject`)를 그대로 본다. 패키지 이름 ≠ 디렉터리 이름은 tangdown TGL-005 | 문서 이름 = 파일 이름 = 테이블 키·operationId |
| YGV-020 | 흐름 문서의 자원 문서 참조는 패키지 `..`(services) 하나. 옛 `../<table>`과 그 밖의 `../…`는 거부 | 자원 문서가 한 패키지 |
| YGV-023 | 문서 간 판정 별칭이 `..`이어야 한다. 대상 사안의 종류는 지금처럼 이름 꼴로 정한다 | 같음 |
| YGV-030 | 은퇴 | 대상 사안이 없으면 tangdown TGV-009, `..`에 자원 문서가 없으면 TGV-028(패키지 검사) |
| YGV-031 | 다른 디렉터리 사이만 | 한 디렉터리 안은 tangdown TGV-031 |

### Pub/Sub을 features로(E21, 2026-12-05, 사용자 결정)

사용자 결정: 프로파일은 `tangdown:내부`·`발생 시`·`매 …마다`를 쓰지 않는다(tangdown 언어 기능으로는 남는다). 발행은 features op의 `publish`, 구독은 feature의 `topics`(handle = `On` 접두사 업무 엔드포인트 `services/<feature>/<handle>.md`). 처리기의 입력 루트는 `message` 하나, `response` do는 진단, Model do·data·트랜잭션은 op와 같고, op 문서처럼 1:1(OpenAPI와는 대조하지 않음). TANGDOWN 발행은 tangstd `queue`.`Publish` 그대로. 아래 꼴은 에이전트 설계다.

| 코드 | 바뀜 | 이유 |
|---|---|---|
| YGV-010 | 틱만이 아니라 `tangdown:내부` 줄을 모두 낸다(`tg10Internal`) | 사용자 결정 |
| YGV-011 | 자원 문서의 내부 줄은 내지 않는다(YGV-010이 어느 문서든 낸다) | 같은 줄에 두 진단을 내지 않는다 |
| YGV-013 | 업무가 하나가 아니면 낸다. 업무 없는 문서(사안 전용, 내부 줄만)는 넘긴다 | 이벤트 문서가 없어졌다. 내부 줄만 있는 문서는 YGV-010 하나로 |
| YGV-029 | 업무가 있는 흐름 문서는 `message`도 루트로 안다 | 업무가 op인지 처리기인지는 features가 정한다. 종류에 맞는 루트는 교차 검사 YGV-036이 본다 |
| YGV-033 | op와 함께 topic handle도 문서 1:1 | 사용자 결정(YGV-033 계열) |
| YGV-036 (새) | 처리기가 `request`·`query`·`current-claim`·`client`를 읽거나 op가 `message`를 읽는다 | 사용자 결정(처리기 입력은 `message`뿐). 단독 검사는 문서가 처리기인지 모르므로 교차 검사 |
| YGV-037 (새) | 처리기의 `response` 패키지 do, `맥락["response"]` 출력 | 사용자 결정(응답 do 진단). 출력도 같은 뜻이라 함께 |
| YGV-038 (새) | 처리기의 `맥락["message"]["x"]`에서 `x`가 구독 `message` 필드(kebab)가 아니다 | 사용자 결정(교차 4) |
| YGV-039 (새) | op 문서의 `queue`.`Publish` do: `topic`이 문자열 그대로가 아니거나 op `publish`에 없거나, `payload` 객체 키가 `message` 필드(kebab)와 다르거나, `publish`에 적은 토픽을 발행하지 않는다. 처리기의 발행도 낸다(`topics`에 발행 명세가 없다) | 사용자 결정(교차 3) |

- **`한 번만` lint는 두지 않는다**: 메시지는 다시 올 수 있지만 `한 번만`은 실행 한 번의 맥락 안에서만 반복을 막는다(tangdown `OnceDone`/`OnceMark`는 맥락 키). 생성된 처리기는 메시지마다 맥락을 새로 만들므로 `한 번만`은 재전달을 막지 못한다. 없다고 lint를 내면 효과 없는 표시를 요구하게 된다. 재전달 안전은 트랜잭션(실패하면 모두 롤백)과 멱등한 쓰기로 얻는다.
- 재시도: 처리기가 error를 돌려주면 큐 런타임에 맡긴다(레거시와 같다. memory 백엔드는 발행한 쪽에 그 error를 돌려준다).
- 교차 검사의 맥락 참조는 `references()`(규칙 인자·근거·필수·do 최상위 인자)를 그대로 쓴다. do 인자 객체 안쪽의 맥락 참조는 YGV-029처럼 보지 않는다.

### 응답 정의 삭제(2026-12-05, 사용자 결정)

| 코드 | 바뀜 | 이유 |
|---|---|---|
| YGV-025 | 지움(codes.yaml 항목·상수·규칙·시험). 빈 번호로 두고 다시 매기지 않는다 | 정의 `` `응답` 은 ["<필드>=<원천>", …] 을 뜻한다 `` 꼴을 없앴다. 응답은 tangstd `response` do(`JSON` 등)로만 만든다. 그 버전으로 릴리스한 적이 없어 은퇴 표기·안내 진단을 두지 않는다 |
| YGV-028 | 예약 이름 `응답`을 뺐다: `응답`은 보통 정의 이름이다(패키지 안에서 유일, TGV-030) | 같음 |
| YGV-029 | 응답 원천 경로가 없어졌다 | 같음 |

### 사안 절 선택·같은 패키지 사안 공유(2026-12-05)

tangdown 9386592: 사안 절은 선택이고 사안·업무·내부가 모두 없으면 TGP-005. 같은 패키지 문서끼리는 사안을 이름으로 쓴다(do 조건, 별칭 없는 판정). 사용자 결정: 프로파일도 같은 패키지 사안 공유를 허용하고, feature 폴더에 업무 없는 사안 전용 문서를 둘 수 있으며, op 1:1 검사는 업무가 있는 문서에만. 나머지(아래 "에이전트 설계")는 사용자 결정이 없다.

| 코드 | 바뀜 | 근거 |
|---|---|---|
| (없음) | 사안 절 없는 op 문서, 같은 패키지 사안을 쓰는 do 조건·별칭 없는 판정은 원래 프로파일 진단이 없었다. 시험으로 고정(`TestCheckNoCases`, `TestCheckPackageCases`) | 사용자 결정 |
| YGV-013 | 업무·내부가 모두 없는 흐름 문서(사안 전용 문서)는 넘긴다(`casesOnly`) | 사용자 결정 |
| YGV-033 | 바뀌지 않음: 원래 업무만 짝짓는다 | 사용자 결정 |
| YGV-029 | 사안 전용 문서의 루트 어휘는 자원 문서와 같다(kebab 키 아무것, `message` 빼고) | 에이전트 설계: 판정 전용 문서라 부르는 문서가 맥락을 채운다 |
| YGV-023 | 바뀌지 않음: 같은 패키지 사안(별칭 없음)은 문서 간 판정이 아니라 관문 제한이 없다. `..` 판정은 거절이 있는 문서에만 둘 수 있어 사안 전용 문서의 `..` 판정은 YGV-023 | 에이전트 설계(지금 구현을 그대로 둠) |
| — | 사안 전용 문서의 종류(Kind)는 자리대로 흐름 문서, 이름 꼴은 흐름 문서와 같은 PascalCase(YGV-002) | 에이전트 설계(지금 구현을 그대로 둠) |

- 단독 규칙은 모두 Go다. if 2단계 안에서 끝나고 예외·면제·연쇄 억제가 없어 tangine 그래프를 쓰지 않는다(2026-12-11에 더한 YGV-040·041, YGL-001~002도 같다).
- 문서 사이 규칙은 TANGDOWN 문서끼리만 본다(다른 SSOT 아님). 문서 간 참조·순환은 tangdown 패키지 검사가 md를 직접 읽어 본다(R7 해결).

### 내장·로컬 경로와 외부 공개 패키지 참조

`tangstd/<패키지>`와 `tangdown/<패키지>`는 내장 접두사다. 외부 공개 패키지는 `example.org/provider/parse`처럼 전체 Go import 경로로 쓴다. 명세 폴더 또는 그 상위의 `go.mod`에서 제공 모듈을 해석할 수 있어야 한다. 로컬 모듈이면 `require`와 `replace`를 함께 둔다. 용골은 `go list -find -mod=readonly`로 확인한 모듈 디렉터리를 생성 백엔드의 `replace`에 연결한다. 다른 컴퓨터에서는 명세에서 다시 생성한다. 전이 의존성의 로컬 `replace`는 승계하지 않는다.

제공자는 공개 사안·업무·시스템을 지원하는 Tangdown으로 다시 생성해야 한다. 용골 앱의 `internal/tangdown`은 비공개이므로 재사용할 명세는 별도 공개 패키지로 생성한다. [독립 모듈 실행 시험](../cli/external_package_test.go)에서 사안 결과를 조건으로 삼아 업무를 호출하고 시스템을 실행하는 예를 볼 수 있다.

| 코드·자리 | 바뀜 | 근거 |
|---|---|---|
| YGV-020 | 앱 안의 상대 문서 참조만 허용한다. 외부 공개 패키지 경로와 상대 문서 경로를 구분한다. | 사용자 결정 |
| YGV-015·YGV-034·YGV-037·YGV-039, 거절·응답 판별 | 경로 상수(`pathErrors`·`pathResponse`·`pathQueue`·`pathPolicy`·`pathState`·`pathExpression`·`pathGoogle`·`pathMfa`, oa-tg `errorsPackage`·`responsePackage`)를 문서 쪽 논리 경로 `tangstd/<패키지>`로. Funcs 대조는 링크한 Go 패키지(`tangineFuncs`)를 그 논리 경로로 찾는다 | 같음 |
| YGV-034 | tangstd 대조를 errors·queue·policy·state·expression에서 tangstd 패키지 전부(`tangineFuncs`, 27개)로 넓힘. 없는 `tangstd/<패키지>`도 YGV-034. `in:`이 와일드카드 `*`이면 인자 이름을 따지지 않음(`response`.`JSON`) | 문제 보고 2026-12-11 ygv034-misses-tangstd-auth: tangstd auth `Funcs`에 없는 `인증`.`Logout`을 검사가 통과시키고 생성 백엔드 빌드에서야 깨졌다 |
| 생성기 | `seeImportPath`가 논리 경로를 Go import 경로로 푼다: TANGDOWN 패키지 디렉터리 → 생성 패키지, `yongol/model` → `<backend.module>/internal/model`, `yongol/serve` → `<backend.module>/internal/serve`, `tangstd/<p>` → TANGDOWN 생성기가 패키지별 표준 모듈을 선택, `tangdown/<p>` → `github.com/tangine/tangcore/go/pkg/<p>`, 외부 공개 패키지 → 전체 경로 유지, 그 밖(`internal/…` 포함) → `<backend.module>/<경로>`. 표준 패키지를 제외한 별칭을 `GenerateOptions.Imports`로 넘겨 tangdown gen이 go.mod를 찾아 풀지 않게 한다. 생성 Go 코드의 import는 Go 경로 그대로다 | 같음 |
| YGV-020·YGV-034 | 내장 `yongol/serve`를 더했다(do `Run`). `yongl check`의 Funcs 대조가 사용자 코드 패키지처럼 본다. 명령이 띄울 서버가 없는 프로젝트(manifest `Effective.Serves`가 아님)에는 그 패키지가 없어 YGV-034다 | 사용자 결정(복합) |

### 거절 인자와 상태, 업무 출력

아래 표는 거절 응답과 업무 출력 규칙의 이전 코드와 현재 진단 코드를 대조한다.

| 옛 규칙 | 새 코드 | 수준 | 내용 | 근거 |
|---|---|---|---|---|
| S-13·S-17·S-20(@empty·@exists·@state 문구 필수), S-68(@eval 상태 명시) | YGV-040 | check | 거절 `error`.`Response`에 `code`·`message`가 없거나, 글자값 code가 정수가 아니거나 message가 문자열이 아니다(맥락 값은 통과) | tangstd `errors.Response`는 둘을 `Arg[int64]`·`Arg[string]`으로 읽고, 없거나 종류가 틀리면 평범한 error를 돌려 생성 `failure()`가 500으로 답한다. YGV-034는 이름만 보고 빠진 입력은 선택 입력일 수 있어 알리지 않으므로 넓히지 않고 새 코드로 했다 |
| S-58(오류 상태 IANA 범위) | YGV-041 | check | 거절의 글자값 code가 등록된 4xx·5xx 상태(`net/http` `StatusText`, 400~599)가 아니다 | 생성 `failure()`가 400~599 밖을 500으로 바꾸고, 범위 안 미등록 코드(499 등)는 그대로 나간다. 옛 규칙은 100~599였으나 거절은 오류 응답이라 4xx·5xx로 좁혔다 |
| S-62(결과 변수 미사용, ERROR) | YGL-001 | **lint**(수준 낮춤) | do 출력 키 `맥락["k"]`를 같은 폴더(TANGDOWN 패키지) 문서도, 자원 문서도 읽지 않는다(`response`는 생성 처리기가 읽어 뺀다). 읽기는 규칙·노드 인자와 근거, 필수, do 인자(객체·배열 안까지)다 | 옛 ERROR는 Go 미사용 변수가 컴파일되지 않아서였다. 생성 백엔드는 맥락을 맵으로 들고 있어 죽은 쓰기도 빌드·실행된다. 같은 패키지 문서끼리 사안을 쓸 수 있고 관문이 자원 문서에서 행 키를 읽으므로 `Check`의 문서 사이 규칙으로 둔다 |
| S-36(@put·@delete 뒤 같은 변수 @response, WARNING) | YGL-002 | lint | 출력 없는 `yongol/model` do가 `{id: 맥락["k"]["id"]}`로 앞서 쓴 행을 바꾼 뒤, 그 키를 다시 쓰지 않고 tangstd `response` do가 `맥락["k"]`를 읽는다 | 맥락에는 바꾸기 전 행이 남아 응답이 옛 값을 낸다(RETURNING으로 다시 쓰면 통과) |
| S-37(외래 키 @get 뒤 @empty·@exists 없음, WARNING) | YGL-003(은퇴) → tg-mo TGMOV-009 | — | 은퇴(2026-12-11, 사용자 결정). 외래 키 조회만이 아니라 `:one`·`:execrows` Model do 전부의 결과를 do 뒤 거절이 판정해야 한다는 tg-mo TGMOV-009(check)가 덮는다. 쿼리 종류를 알아야 해서 TANGDOWN 단독이 아니라 TG↔MO 교차 규칙이다 | 남은 차이: `:many` 쿼리로 찾는 외래 키 조회는 TGMOV-009가 보지 않는다(빈 목록이 정상 답) |
| S-70(@post·@put 입력에 예약 출처 통째 금지, ERROR) | tg-mo TGMOV-010 | check | `yongol/model` do 인자의 값 꼴이 쿼리 매개변수 꼴에 안 맞는다. 값 꼴은 출처를 따라간다: `맥락["request"\|"query"]["x"]`는 업무 이름(operationId) op의 OpenAPI 필드 형, `맥락["current-claim"]["x"]`는 manifest claim 형, `맥락["client"]["ip"\|"user-agent"]`는 문자열, 같은 문서의 모델 do 결과 키는 그 쿼리 결과 열(DDL), 글자값은 그 자체. 매개변수 꼴은 비교·대입·INSERT 열(DDL)과 형 변환, LIMIT·OFFSET에서 끌어낸다. 예약 뿌리 통째(`request`·`query`·`current-claim`·`client`·`message`)는 어느 매개변수에도(jsonb 포함) 못 넣는다. 끝까지 따라가지 못한 값·매개변수는 판정하지 않는다 | 생성 model do는 `convert.Fit`(JSON으로 바꾼 뒤 sqlc 형으로 `json.Unmarshal`)으로 매개변수를 채워 꼴이 틀리면 실행 중 500이다. 이름만 보는 TGMOV-002와 달리 값을 봐야 해서, 쿼리 매개변수 형(DDL)을 알아야 하므로 TANGDOWN 단독이 아니라 TG↔MO 교차 규칙이다(2026-12-11 사용자 승인: 통째는 jsonb에도 금지, 모델 do 출력·사용자 코드 객체는 jsonb 허용). 남은 차이: tangstd·사용자 코드(`Funcs`) 출력 키, `message` 필드, numeric·bytea·json·시간·enum 열 값은 보지 않는다 |

- 옛 `!` 경고 억제는 여전히 없다. YGL은 lint라 생성을 막지 않는다.
- testdata `zenflow`(ko·en) ExecuteWorkflow 8·10번의 읽히지 않는 출력(`action-result`, `execution-logs`)을 YGL-001에 맞춰 뺐다(do는 그대로 돈다).

### 상태 기계 교차 규칙

features 상태(`tables.<t>.states`)와 자원 문서 전이 사안(`Set.Transitions`)을 대조한다. 모두 `CheckOps`(features 교차)에 있다. "op가 전이를 판정한다"는 op·처리기 문서의 자기 사안과 do 조건에서 판정 노드를 따라(같은 폴더 사안 문서, `..` 자원 사안, 자원 사안이 쓰는 자원 사안) 닿는 전이 사안이다(`Document.reachedCases`).

| 옛 규칙 | 새 코드 | 수준 | 내용 | 근거 |
|---|---|---|---|---|
| XFS-01(features 상태 ↔ stateDiagram, ERROR), XMS-25(@state 전이 ↔ stateDiagram 사건, ERROR) | YGV-042 | check | 전이 사안이 features 간선이 아니거나 선언 안 된 상태를 쓰거나 상태 없는 테이블의 것이다(사안 위치). features 간선에 전이 사안이 없다(카탈로그 상태 위치). `X → X`는 간선이 아니라 상태 조건이라(features FTV-019) X 선언만 본다 | stateDiagram이 없어져 features states가 상태 기계 정본, 전이 사안이 그 판정이다. 두 옛 규칙을 간선 집합 양방향 대조 하나로 합쳤다. 상태 이름 ↔ DDL CHECK는 tg-pg TGPGV-002 |
| XSM-23(stateDiagram 사건에 SSaC 함수 없음, ERROR) | YGL-004 | **lint**(수준 낮춤) | 어느 op·처리기 문서도 판정하지 않는 전이 사안(사안 위치) | 옛 구조는 사건 이름 = 함수 이름이라 깨진 참조였다. 전이 사안은 이름으로 op를 가리키지 않아 쓰지 않는 사안은 죽은 선언일 뿐이다 |

- XSM-27(상태 자원 POST/PUT/DELETE에 @state 없음, WARNING)과 XSM-26(상태도 사건 함수에 @state 없음)은 tangdown에 두지 않는다: 한때 lint YGL-004(features data U ↔ 전이 판정)로 넣었으나, 면제 문법 없이 상태 아닌 열만 바꾸는 op까지 걸려(nisabit 8건) 지웠다(2026-12-12). "상태 열 쓰기 ↔ 전이 판정"은 Model SQL(`UPDATE … SET <상태 열>`)을 보는 tg-mo로 이관(코드는 data 에이전트가 정함). YGL-005(쓰지 않는 전이)를 그 번호로 당겼다.
- testdata `zenflow`의 `active → paused`·`active → archived`는 쓰는 op가 없어 features와 함께 돌리면 YGL-004다(옛 상태도에도 op 없는 사건이었다). 단독 `Check`에는 들어가지 않으므로 예제를 고치지 않았다.

## 교차 규칙 (X1은 YGV-033, X3은 YGV-042, X4의 쓰지 않는 전이는 YGL-004·그 밖의 자원 사안은 YGL-006, X8의 필수 중복은 YGV-035, X12의 이름·종류·in/out은 YGV-034·버린 출력은 YGL-005로 구현, 나머지는 구현하지 않음)

추출 모델이 입력을 준다. "그래프"는 면제·예외가 있어 tangine 그래프가 맞다는 의견.

| # | 대조 대상 | 내용 | 입력 | 방식 |
|---|---|---|---|---|
| X1 | features | 모든 op에 op 문서 `services/**/<Op>.md`가 있다. 업무가 features op다(이벤트 문서 제외) — **구현: YGV-033 `CheckOps`** | `Set.Docs` 경로·업무 | Go |
| X2 | features | 자원 문서 주제가 `tables` 키다 | 주제 | Go |
| X3 | features | 전이 집합(`Set.Transitions`)이 `tables.<t>.states` 맵의 간선 집합과 같다. 전이 상태가 모두 선언 상태다 — **구현: YGV-042 `CheckOps`**(레거시 XFS-01·XMS-25, `X → X`는 상태 선언만) | Transitions | Go |
| X4 | features·DDL·Models | 상태 열 쓰기 ↔ 전이 판정: tg-mo로 이관(코드는 data 에이전트가 정함, 레거시 XSM-27·XSM-26). 어느 op도 쓰지 않는 전이는 — **구현: lint YGL-004**(레거시 XSM-23), 판정은 판정 노드를 따라 닿는 전이(`reachedCases`). 전이가 아닌 자원 사안도 어느 op·처리기도 판정하지 않으면 — **구현: lint YGL-006**(레거시 XSP-29 Rego allow ↔ SSaC `@auth`, ERROR에서 낮춤: 쓰지 않는 사안은 YGL-004와 같은 죽은 선언이고, 사안 이름 끝 `권한`에 뜻이 없어 권한 사안만 가르지 않는다, X15) | reachedCases | Go |
| X5 | DDL | 전이의 상태 열이 그 테이블 열이다. 초기 상태 = 열 `DEFAULT`(레거시 XDM-28, features 첫 상태) | Transitions | Go |
| X6 | Models·features | 전이를 판정한 op가 상태 열을 바꾸는 Model do의 리터럴 인자(`status: "active"`)가 그 전이의 `to`다(요청 값이면 전이마다 `request` 비교가 있다) | Checks, AST do 인자 | Go |
| X7 | manifest | `current-claim` 경로 둘째 단계가 `backend.auth.claims` 키의 kebab 꼴이다. `policy`.`IsInRole`의 `role` 리터럴이 `roles`에 있다(레거시 XNP-63/XPN-64) | References, AST 규칙 인자 | Go |
| X8 | OpenAPI | `request` 경로 둘째 단계가 그 op의 매개변수·요청 본문 속성의 kebab 꼴이다(미구현). 요청 입력의 필수 여부는 OpenAPI `required`가 단일 원천이다: 다리가 늘 채우는 `request`·`query` 루트를 `필수다`로 다시 쓰면 중복이다(YGV-035, 사용자 결정 T11 — TANGDOWN `필수다`는 필드 경로가 아니라 루트 하나만 받으므로 OpenAPI 대조 없이 문서 하나에서 판정한다). `message`·`client`·`current-claim`·do 출력의 `필수다`는 다른 원천이라 허용 | References | Go |
| X9 | DDL | 행 키 루트(자원 문서, 행 키에 쓴 do 출력)의 둘째 단계가 그 테이블 열의 kebab 꼴이다 | References | Go |
| X10 | Models (`yongol/dbs/<DB>/models/<featureId>/*.sql`) | Model do 출력 키 루트의 둘째 단계가 그 쿼리 결과 열의 kebab 꼴이다. `:exec` 쿼리에 출력이 있으면 오류 | References, AST do 출력 | Go |
| X11 | Models | `yongol/model` 함수 이름이 Models의 쿼리 이름(`-- name:`)이다. 쿼리는 놓인 DB 폴더의 DB에 붙고 이름이 모든 DB를 통틀어 유일하므로(MOV-001) DB 별칭이 없다. do 인자 이름이 쿼리 매개변수의 kebab 꼴과 같은 집합이다(snake 변환은 생성기) | HostRefs, AST do 인자 | Go |
| X12 | Registry(`Funcs`) | host 함수가 `Funcs`에 등록돼 있고 종류가 같다, do 인자·출력 이름이 Usage `in:`/`out:` 이름이다 — **구현: YGV-034**(사용자 코드 `CheckFuncs`, tangstd 전부 단독 규칙). Usage에 `out:`이 있는 사용자 코드 do를 출력 블록 없이 부르면 결과를 버린 것이다 — **구현: lint YGL-005**(레거시 XSF-46 WARNING, `CheckFuncs`; Usage를 모르면 보지 않는다). 남은 것: 원천 타입 ↔ Usage 타입(레거시 XFS-39/73·XFS-44·XFS-70·S-57) — 대상 없음(2026-12-12 확인): 사용자 코드 `custom.Func`가 In/Out 이름만 들고 타입을 버리고(`custom` 쪽 `paramNames`), 원천 타입은 OpenAPI·DDL·manifest claim이라 TANGDOWN 단독으로는 알 수 없다(oa-tg·tg-mo 교차 몫, tg-mo TGMOV-010이 모델 do 쪽을 본다). `tangdown/<패키지>` 등 그 밖의 외부 Go 모듈의 `Funcs` | HostRefs, AST do 인자·출력, custom `Package.Funcs` | Go |
| X13 | OpenAPI | `response`.`JSON` do 인자 객체의 최상위 키가 그 op 2xx 응답 스키마 속성이다(레거시 XOS-69) | AST do 인자 | Go |
| X14 | OpenAPI | 거절 do(`error`.`Response`)의 `code`가 그 op 응답에 선언돼 있다 | AST do 인자 | Go |
| X15 | features·manifest | 공개 아닌 op에 권한 관문(`policy` 규칙을 쓰는 자원 사안의 관문)이 있다. 면제: features `public`, "로그인 사용자 누구나"를 선언한 op. 권한을 이름 꼴로 가리지 않으므로 "권한 사안"을 무엇으로 볼지(사용자 결정 대기). 레거시 XDS-82(공개 도메인 DELETE에 admin delete 허용 규칙 없음)도 같은 결정을 기다린다(2026-12-12 이행 때 결정 없음 확인, 구현하지 않음) | Checks, features | 그래프(면제) |
| X16 | Hurl | 권한 관문이 있는 op에 403 시험이 있다(레거시 XOH-12/13, 무조건 허용 권한은 면제) | Checks | 그래프(면제) |
| X17 | TANGDOWN 문서 사이 | `큐`.`Publish` do의 `topic` 인자마다 같은 이벤트의 이벤트 문서가 있고 그 반대도(레거시), `message` 경로가 발행 `payload` 객체의 키다 | AST do 인자, AST Internals, References | Go |
| X18 | DDL | 자원 문서 주제가 DDL 테이블이다 | 주제 | Go |

## tangdown 쪽 요구사항 (tangdown를 고치지 않고 적어 둠)

| # | 파일·함수 | 무엇 | 이유 |
|---|---|---|---|
| R1 | `pkg/check/detect_locale_file.go` `detectLocaleFile` | (필요 없음) 공개 로캘 판별 또는 로캘 자동 `Encode` | yongol은 manifest `backend.tangdown`(`ko`/`en`)로 로캘을 명시받아 `codec/ko`·`codec/en`을 직접 고른다. 문서마다 판별하지 않으므로(사용자 결정) 판별 함수가 필요 없다 |
| R2 | `pkg/ast/exec.go` `Exec`, `pkg/codec/ko/parse_do_exec_ko.go` | do 인자·출력 절 — **해결(tangdown v0.1.0)**: `` {id: 맥락["request"]["id"]} 로 `모델`.`Q` 해서 {result: 맥락["wf"]} 에 쓴다 `` | 정의 절 바인딩 우회(YGV-025 일부·026·027)를 걷어냈다 |
| R3 | `gen/render_do_statement.go`(`fn(t.Ctx())`) | do 인자 — **해결(tangdown v0.1.0)**: 거절 `{code: 404, message: "Workflow not found"} 로 `error`.`Response` 한다` | 거절 메시지를 쓸 곳이 생겼다 |
| R4 | (반영함, tangdown 74bffa7) | 모든 문장의 열·끝, 부분 범위 `ast.Span`, `SubjectSpan` | yongol 진단이 그 범위를 쓴다(위 "위치") |
| R5 | (필요 없음) | 조건식 순회 함수 공개 | tangdown가 조건식을 걷어내 yongol `flattenExpr`도 은퇴했다 |
| R6 | `pkg/diag` | 공개 진단 타입(경로·줄·열·코드·문구) — **해결**: `diag.Diagnostic`·`diag.List`·`diag.FromError`, 코드 `TGP-NNN`/`TGV-NNN`/`TGL-NNN`. yongol은 그대로 전달한다 | 문자열 쪼개기와 임시 코드를 걷어냈다 |
| R7 | `tangeul/registry` `DiagnosePackage` | 문서 간 판정 대상 존재·순환 검사 — **해결**: 디렉터리를 패키지로 md를 직접 읽는다(TGV-009, TGV-027, TGV-028) | YGV-030을 은퇴했다 |
| R10 | `tangeul/registry` `DiagnosePackageWith(dir, PackageOptions{HostKeys})` | 본문 단계 순서의 맥락 읽기(TGV-041) — **해결**: `set_package_diags.go`가 예약 루트(`hostContextKeys`)를 넘긴다 | YGV-029의 업무 문서 do 인자 몫을 넘겼다 |
| R8 | 모듈 공개 | `github.com/tangine/tangcore/go` 공개 | `go.mod`의 상대 경로 `replace`로 연결 |
| R9 | `ast/internal.go` `Internal.Event` | 이벤트 이름을 백틱 없이 정규화 | 한국어 파서는 `` "`workflow.executed`" ``를 백틱째 넣는다 |

## 모듈 의존

- TANGDOWN CLI 명세는 `tangdown`에 있고 파서, 검사, 생성기와 런타임은 `github.com/tangine/tangcore/go`에 있다.
- Yongol의 `go.mod`는 엔진을 `../../tangine/tangcore/go`로 연결한다. `go.work`를 사용하면 같은 엔진 디렉터리를 등록한다.
- 논리 경로 `tangdown/check`는 `github.com/tangine/tangcore/go/pkg/check`를 가리킨다. 런타임과 검사 호스트 중 어느 쪽을 참조해도 백엔드의 `go.mod`에 tangcore를 포함한다.
- tangine과 tangstd 계열 모듈도 `go.mod`에서 상대 경로로 연결한다. 생성한 프로젝트는 Yongol 빌드에 사용한 로컬 모듈을 참조한다.

## 예제 옮겨 쓰기

`testdata/zenflow/services`, `testdata/gozhip/services`. tangdown 패키지 검사 + 프로파일 검사 진단 0(`TestCheck`). 같은 feature 폴더(`workflow`)의 op 문서는 한 패키지라 사안·규칙 이름을 문서마다 나눴다(`실행 워크플로 확인`, `실행 조직 확인` 등, TGV-030). 자원 사안 하나만 보는 관문은 do 조건 `` `워크플로`.`실행 권한` ``처럼 바로 쓰고, 전이 여럿을 묶는 관문(`상태 확인`)만 관문 사안으로 둔다. 권한은 `policy`(`IsInRole`·`IsOwner`), 행 있음과 요청 목표 비교는 `expression`, 전이의 현재 상태는 `state`.`IsCurrentState` 규칙이다. 응답은 `ActivateWorkflow`·`Login`·`UpdateContractStatus`가 tangstd `response`.`JSON` do로 만든다.

| 문서 | 원본 | 보이는 것 |
|---|---|---|
| `zenflow/services/workflows.md` | `policy/authz.rego`(workflow), `states/workflows.md` | 권한 사안 3, 전이 5 |
| `zenflow/services/auth/Login.md` | `service/auth/Login.ssac` | 로그인(`@verify-password` → 조회 + tangstd auth `VerifyPassword` 술어 + 401 거절, `IssueToken` do 출력) |
| `zenflow/services/workflow/CreateWorkflow.md` | `CreateWorkflow.ssac` | 권한 관문(do 조건 `` `워크플로`.`생성 권한` ``, 403) + 생성 |
| `zenflow/services/workflow/ActivateWorkflow.md` | `ActivateWorkflow.ssac` | 404·403·402·409 관문, 전이 2개 판정, 상태 바꾸기 |
| `zenflow/services/workflow/ExecuteWorkflow.md` | `ExecuteWorkflow.ssac` | 관문 다섯, 외부 do(한 번만), Model do, 발행 |
| `zenflow/services/webhook/OnWorkflowExecuted.md` | `OnWorkflowExecuted.ssac` | 처리기 문서(업무 `OnWorkflowExecuted`, features `topics`의 handle), `message` 루트 |
| `gozhip/services/contracts.md` | gozhip `policy/authz.rego`(contract), `states/contracts.md` | 권한, 요청 목표를 함께 보는 전이 4 |
| `gozhip/services/contract/UpdateContractStatus.md` | gozhip `UpdateContractStatus.ssac` | 권한 먼저, 전이 4개 판정 |

옮기며 표현되지 않은 것:

| 레거시 | 상황 |
|---|---|
| `@put` 뒤 같은 쿼리로 다시 읽기(`@get updated = FindByID`) | 갱신 쿼리를 `RETURNING *`으로 바꿔 같은 행 키에 다시 쓴다(ActivateWorkflow 9번) |
| `@state`의 "현재 상태 → 목표" 짝 | 목표가 고정인 op는 Model do 리터럴 인자로만 드러난다(X6). 목표가 요청 값인 op는 자원 문서 전이 사안에 "요청 목표가 아님"(`expression`.`NotEquals`) 예외 규칙을 더했다(contracts) |
| `@ownership … via` 조인 소유 | op 문서가 부모 행을 따로 조회해야 한다(do 하나 더) |
| `!` 경고 억제, `@no-pagination`, `@state-neutral` | 없음. 교차 규칙의 면제 수단을 따로 정해야 한다 |
| 초기 상태 `[*] --> X`, 종료 `X --> [*]` | features·DDL 몫 |
| 외부 do의 보상(`CancelAction`, `되돌린다`) | tangdown에서 결정 대기라 뺐다(ExecuteWorkflow) |
