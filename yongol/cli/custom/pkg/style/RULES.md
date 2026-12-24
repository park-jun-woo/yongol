# style 규칙 목록 (설계 문서)

이 문서가 style 단독 규칙·부분집합·빌드 위임의 SSOT다. 구현(`rules.go`의 규칙 표, 파서, `Build`)은 이 문서를 따른다.
교차 규칙(STML·manifest와 맞대는 것)은 마지막 절에 목록만 있고 구현하지 않았다. 진단 코드는 `CS` + `P`(파싱, check)·`V`(검증, check)·`L`(린트, lint) + 세 자리 번호다(`CSP-001`, `CSV-004`, `CSL-004`). 코드 목록·옛 코드 대응은 `codes.yaml`(아래 "진단 코드 목록").

## 무엇인가

`style.css`는 시각 설정의 SSOT다. 레거시 `DESIGN.md`(YAML 앞머리 + 산문, `pkg/parser/design`)를 대체한다. 형식은 **Tailwind CSS v4 CSS 방식의 부분집합**이다.
YAML 자체 형식을 만들지 않은 까닭: Tailwind 공식은 YAML을 지원하지 않고, 토큰과 변형(컴포넌트 클래스)을 한 파일에 담는 표준 형식은 v4 CSS뿐이다. AI가 익숙한 표준 표면을 빌리고 검사기로 부분집합에 묶는다.

```css
@import "tailwindcss";
@custom-variant dark (&:where(.dark, .dark *));   /* 선택: 없으면 prefers-color-scheme */
@theme {                                           /* 토큰 */
  --color-*: initial;                              /* 기본 팔레트 끄기(CSL-005 권고) */
  --color-primary: #FF6F0F;
  --color-on-primary: #1C1B17;
  --radius-lg: 12px;
  --breakpoint-md: 48rem;
}
@layer components {                                /* 컴포넌트 클래스(변형) */
  .btn-primary { @apply bg-primary text-on-primary rounded-lg px-4 py-2 dark:bg-primary/90; }
}
```

- STML은 화면 구조·배치만 정하고 `class`에는 `@layer components`의 컴포넌트 클래스만 쓴다(유틸리티 금지, 교차 규칙).
- 토큰 → Tailwind가 유틸리티를 만든다(`--color-primary` → `bg-primary`, `text-primary`, …). 컴포넌트 클래스는 그 유틸리티를 `@apply`로 묶는다.
- Tailwind가 만든 CSS는 산출물이다(SSOT 아님).

## 파일 위치·앱

| 파일 | 담는 것 |
|---|---|
| 앱 시트: `yongol/<앱>/style.css` | `@import "tailwindcss"`, `@custom-variant dark`, 그 앱의 모든 토큰, 모든 컴포넌트 클래스 |

결정과 근거:
- 앱마다 앱 폴더(`yongol/<앱>/`: `features.yaml`, `api/openapi.yaml`, `services/`, `frontend/`, `style.css`, `tests/`)를 둔다. 시트는 앱마다 **하나**이고 그 앱 안에서 완결된다: 앱끼리 나눠 쓰는 공용 시트도, 다른 시트를 덮어쓰는 시트도 없다. manifest에는 시트 자리를 정하는 키(`frontend.style`, `domains:`)가 없다.
- 레거시는 `frontend/DESIGN.md`(관례) 또는 `manifest.frontend.design`(경로) 하나였다. 실제 DESIGN.md는 nisabit 하나뿐(단일 사이트)이다.
- 호출자는 앱마다 `ParseDir(<specs>/<앱>, layout)`을 부른다. 앱 시트가 없으면 CSP-001.
- 읽지 않는 시트는 조용히 버리지 않는다: 후보 자리(앱 폴더, `frontend/`, `Layout.Frontends` 폴더)의 `style.css` 가운데 앱 시트가 아닌 것은 CSP-010(Advice: 앱 폴더의 `style.css`로 옮기기). `frontend/`·`Layout.Frontends` 폴더의 `DESIGN.md`는 CSL-001(lint).

## API

| 이름 | 하는 일 |
|---|---|
| `Parse(path, src)`, `ParseFile(path)` | 시트 하나 → `*Sheet` + 파싱 진단(CSP-*, DESIGN.md만 CSL-001) |
| `ParseDir(appDir, layout)` | 앱 폴더의 앱 시트 → `*Set`. `Layout{Shared, Frontends}`는 앱 폴더 기준 경로다: `Shared`는 앱 시트(""이면 `style.css`), `Frontends`는 읽지 않는 `style.css`·`DESIGN.md`를 훑을 frontend 폴더(`frontend`는 늘 훑음). manifest는 import하지 않는다 |
| `Check(set)` | 단독 규칙(CSV-001~009, CSL-002~006) 전부, 위치 순 |
| `Build(set, Tailwind{CLI, NodePath, Timeout})` | 공식 Tailwind v4 CLI로 빌드해 `@apply` 유틸리티 확인(CSV-010~012). CLI가 없으면 CSL-007 하나 |
| `CodeInfos()` | `codes.yaml`(진단 코드 SSOT)의 코드 전부: 요약·옛 코드·설명·예시·고치는 법(`yongl style codes`, `yongl explain`) |
| `Grammar` | `GRAMMAR.md`(style.css 문법서, `yongl style grammar`). ok 코드 블록은 `TestGrammar`가 ParseDir·Check로 check 0을 확인한다 |

모델(`Sheet`, 모든 목록은 원문 순서):
- `Imports []Import{Path, Pos}`
- `Dark *Variant{Name "dark", Selector, Strategy class|data-theme, Pos}` — nil이면 `prefers-color-scheme`(`DarkMedia`)
- `Tokens []Token{Name, Namespace, Key, Sub, Reset, Value, Pos, ValuePos}` — `--text-xl--line-height`는 Namespace `text`, Key `xl`, Sub `line-height`. 네임스페이스는 가장 긴 것(`--font-weight-bold`는 `font-weight`). `--*`는 Namespace `*`
- `Components []Component{Name, Pos, Apply, Utilities []Utility{Text, Variants, Base, Important, Pos}}` — STML↔style 교차 검사가 쓸 컴포넌트 클래스 목록·위치

`Set{Dir, Shared}`가 앱 하나의 style이다(`Dir`은 앱 폴더, `Shared`는 앱 시트. 레거시 `DesignSpec *design.DesignSpec` 자리). 앱이 여럿이면 호출자가 앱 이름을 키로 모은다.

## 파서

- **어휘 분석은 `github.com/tdewolff/parse/v2/css`**(W3C CSS Syntax Level 3, MIT, minify가 쓴다)의 `Lexer`를 쓴다. 문법(부분집합)은 그 토큰 위에 이 패키지가 직접 짠다.
  - tdewolff의 `Parser`는 쓰지 않는다: 압축기용이라 `Values()`가 공백을 접고 토큰 오프셋을 주지 않으며(문법 단위 끝의 오프셋 하나뿐), `@theme`·`@custom-variant`처럼 모르는 at-rule의 블록은 구조 없이 토큰으로 흘려보낸다. 유틸리티 하나하나의 위치가 필요하므로 손실 없는 어휘 분석기 위에 작은 재귀 하강 문법을 둔다.
  - 대안: esbuild는 CSS 파서가 `internal`이라 AST를 가져올 수 없고, gorilla/css는 보관(archived)된 스캐너뿐이며, douceur 등은 gorilla 위의 오래된 파서다.
- **위치**: 어휘 분석기는 손실이 없어(공백·주석 토큰 포함) 토큰 길이를 더한 것이 바이트 오프셋이다. 오프셋 → file:line:col은 줄 시작 표로 바꾼다(열은 바이트, 줄바꿈은 `\n`만 — tangstd `go/pkg/diagnostic` 규칙). tdewolff의 `parse.Position`은 열을 룬으로 세고 `\r`·U+2028도 줄바꿈으로 쳐서 쓰지 않는다.
- `@apply` 뒤는 Tailwind처럼 공백·주석으로만 나눈다(`px-0.5`는 CSS 토큰으론 ident+number지만 유틸리티 하나).
- 부분집합 밖 문장은 진단하고 건너뛰며 계속 읽는다(조용히 버리지 않는다). 파서에는 tangine을 쓰지 않는다.

## 허용 부분집합

| 자리 | 허용 | 거부(코드) |
|---|---|---|
| 최상위 | `@import`, `@theme`, `@layer components`, `@custom-variant dark`, 주석 | 일반 규칙 `div {}`·`:root {}`, `@utility`, `@apply`, `@media`, `@container`, `@supports`, `@variant`, `@keyframes`, `@font-face`, `@tailwind`, `@config`, `@plugin`, `@source`, `@reference`, `@charset`, `@layer base/utilities/theme`, 층 순서 문장 `@layer a, b;` (CSP-003) |
| `@import` | `@import "<경로>";` | `url()`, 미디어 쿼리, `layer()`·`prefix()`·`source()`·`theme()` 옵션, 블록 (CSP-004). 무엇을 가져오는지는 CSV-001(`"tailwindcss"` 하나) |
| `@theme` | 옵션 없는 블록, 안에는 `--이름: 값;`과 네임스페이스 초기화 `--ns-*: initial;`·`--*: initial;` | `inline`·`static`·`default`·`reference` 옵션, 일반 속성, `@keyframes`, 중첩 규칙, 블록 값, 빈 값 (CSP-005). 값의 `var()`·`theme()`는 CSV-003 |
| `@layer components` | `.이름 { @apply 유틸리티...; }` | 클래스 하나가 아닌 선택자 `.a .b`, `.a:hover`, `.a, .b`, `.a.b`, `#id`, `div`, `&` (CSP-006); 본문의 CSS 속성, 중첩 규칙, 둘째 `@apply`, `@apply` 블록, `@apply` 없음 (CSP-007); 빈 `@apply` (CSP-009) |
| `@apply` | 공백으로 나뉜 유틸리티, 변형 접두사(`hover:`, `dark:`, `md:`, `aria-invalid:`, `disabled:` …), 불투명도 수식자 `/90`, 중요 표시 `!` | 임의 값·속성·변형 `[13px]`, `[#123]`, `(--x)`, `[&>*]:`, `data-[x]:` (CSV-009) |
| `@custom-variant` | `dark (&:where(.dark, .dark *))`, `dark (&:where([data-theme=dark], [data-theme=dark] *))` — Tailwind v4 다크 모드 문서의 두 꼴(공백·따옴표 무시) | 블록 꼴, dark 아닌 이름, 다른 선택자, 두 번째 선언 (CSP-008) |

근거:
- 상태·반응형·다크는 모두 `@apply`의 변형으로 표현할 수 있어 중첩 선택자·`@media`가 필요 없다.
- `@theme inline`은 다른 변수를 가리키는 토큰용인데, 부분집합의 값은 리터럴이라 필요 없다. 리터럴이어야 대비를 계산할 수 있고 토큰 한 층이 SSOT가 된다.
- `@utility`·임의 값은 토큰 밖 값을 들여오는 통로라 막는다. 필요한 값은 `@theme` 토큰으로 선언한다.
- 다크 변형 선택자를 두 꼴로 묶는 것은 생성기가 다크 전환 방식(`.dark` 클래스 또는 `data-theme`)을 알아야 하기 때문이다(`Variant.Strategy`).
- 기본 스타일(`@layer base`)은 Tailwind preflight가 맡는다. 페이지 바탕은 컴포넌트 클래스(예: `.page-body`)로 레이아웃에 붙인다.

## 수준·경로

- **check**: 생성을 막는다. **lint**: 권고. 파싱 진단은 CSL-001만 lint이고, 파싱에 check 진단이 있으면 `Check`·`Build`를 돌리지 않는다.
- **모든 단독 규칙은 Go(단순)다.** tangine 그래프 후보를 따져 보았다:
  - CSL-004(대비)는 면제(비활성 맥락)와 기준 완화(큰 글자 3:1)가 있지만, 둘 다 비교 전에 정하는 평평한 조건(if 한 단계)이고 다른 규칙과 충돌하거나 서로 억제하지 않는다.
  - 연쇄처럼 보이는 것은 모두 if 한 단계로 끝난다: CSV-003은 네임스페이스 없는 토큰(CSV-002 몫)을 건너뛰고, CSV-005는 길이가 아닌 값(CSV-003 몫)을, CSV-006·CSL-002는 px·rem이 아닌 값을, CSL-004는 계산할 수 없는 색을 건너뛴다.
  - 토큰 값으로 판정하는 규칙(CSV-005, CSV-006, CSL-002, CSL-004)은 `withTheme`가 돌린다: 앱 시트의 토큰을 이름마다 하나로 모으고(같은 토큰을 다시 선언하면 마지막 값) 그 테마 하나로 판정한다.

## 진단 코드 목록

코드마다의 요약·옛 코드·설명·예시(bad/good)·고치는 법은 **`codes.yaml`이 SSOT**다(`yongl style codes`, `yongl explain <코드>`; Go 상수는 `diagnostic.GenerateCodes`가 `codes_gen.go`로 만든다). 이 문서는 그 밖의 설계 근거만 둔다.

- 파싱 코드: CSP-001~010(check), CSL-001(lint, `DESIGN.md`). 단독 규칙: CSV-001~009(check), CSL-002~006(lint), 모두 Go(`rules.go`, 수준은 코드 글자에서). 빌드: CSV-010~012, CSL-007.
- 옛 코드(`CS-P01`, `CS-04`, `CS-B01` …, 글자마다 옛 번호 순서를 지켜 001부터 빈칸 없이 매김)와 레거시 DESIGN.md·교차 규칙 이름(V-02, V-04, XVM-01)은 `codes.yaml`의 `legacy`.
- CSL-004는 nisabit `check_contrast.py`를 옮긴 것이다. 레거시 V-01(name 필수)은 manifest `metadata.name`으로 갔다(아래 레거시 처분).

### CSL-004 대비

- 짝: 한 컴포넌트 안의 `bg-<키>`와 `text-<키>`, 키가 그 테마의 `--color-<키>` 토큰일 때만. `bg-primary/50`(반투명), 기본 팔레트 색, 계산할 수 없는 색(`lab()`, `color()`, 알파 < 1, `#rgba`)은 판정하지 않는다. 다른 컴포넌트 클래스와 겹쳐 쓰는 조합(`button button-primary`)은 STML이 정하므로 단독으로는 컴포넌트 하나 안만 본다.
- 맥락: 변형 목록(`""`, `hover`, `dark`, `dark:hover` …). 맥락에 없는 쪽은 마지막 변형을 하나씩 떼며 찾는다(`dark:hover` → `dark` → 바탕).
- 면제: `disabled`·`*-disabled` 맥락(WCAG 1.4.3은 비활성 구성 요소에 적용하지 않는다).
- 큰 글자: 그 맥락의 `text-<키>`가 `--text-<키>` 토큰으로 풀려 24px 이상, 또는 18.66px 이상이면서 `font-<키>`가 `--font-weight-<키>` ≥ 700. 풀리지 않으면 보통 글자(더 엄격한 4.5:1).
- 계산: hex·`rgb()`·`hsl()`는 sRGB 감마를 풀고, `oklch()`는 OKLab → 선형 sRGB(색역 밖은 자름). 상대 휘도 0.2126R + 0.7152G + 0.0722B, 대비 (밝은+0.05)/(어두운+0.05), 반올림하지 않은 값으로 판정. nisabit `DESIGN-TOKENS.md`의 수치(9.88:1 등)와 맞는다.

### CSV-006·CSL-002 크기 순서

크기 이름 순위로 줄 세운 뒤 바로 앞 토큰과만 견준다. 같은 순위가 둘(`md`와 `base`)이면 다음 크기는 그중 뒤에 적힌 것과만 견주므로, `md: 32px, base: 1px, lg: 16px`처럼 같은 순위끼리 값이 엇갈린 경우는 놓친다(같은 순위 둘을 함께 쓰는 일이 드물어 그대로 둔다). 단위 없는 `0`은 CSV-005에서 어느 단위와도 섞인 것으로 보지 않는다.

### 도메인 덮어쓰기 시트 (폐기)

공용 시트를 `@import`하고 토큰 값만 다시 선언하던 도메인 시트(manifest `domains.<n>.style`)와 공용 시트 자리 지정(`frontend.style`)은 없앴다. 앱마다 완결된 시트 하나를 둔다. 그 기능의 코드도 지웠다: 옛 CSP-009(도메인 시트는 있는데 공용 시트가 없음), 옛 CSV-002(도메인 시트의 import), 옛 CSV-003(도메인 시트의 컴포넌트·`@custom-variant`), 옛 CSV-007(공용에 없는 토큰을 도메인에서 선언). 뒤 번호는 빈칸 없이 당겼다: CSP-010 → 009, CSP-011 → 010; CSV-004 → 002, 005 → 003, 006 → 004, 008 → 005, 009 → 006, 010 → 007, 011 → 008, 012 → 009, 013 → 010, 014 → 011, 015 → 012.

### 죽은 토큰 (폐기)

옛 CSL-006(어떤 `@apply`도 쓰지 않는 공용 토큰)은 폐기했다. 토큰이 쓰이는지는 STML class, 컴포넌트 `.tsx`, `var()` 참조처럼 시트 밖을 봐야 답이 나오는 교차 판정이라 style.css 하나만 보는 CSL의 범위가 아니다(쓰이는 토큰을 죽었다고 하는 오탐을 냈다). 뒤 번호는 당겼다: 옛 CSL-007 → CSL-006, 옛 CSL-008 → CSL-007. 색·글꼴 모음 토큰의 쓰임은 교차 패키지 `pkg/cs-st`의 lint CSSTL-002(색, 레거시 XMV-10)·CSSTL-003(글꼴 모음, 레거시 XMV-11)이 `@apply` 유틸리티와 컴포넌트 구현 글을 함께 보고 낸다(2026-12-13).

## 공식 도구 위임 (`Build`, CSV-010~012, CSL-007)

`@apply`의 유틸리티가 실제로 있는지는 Go에 Tailwind 유틸리티 목록을 다시 만들지 않고 **공식 Tailwind CSS v4 CLI(`@tailwindcss/cli`)로 빌드**해 확인한다.

CSV-010(모르는 유틸리티·변형, 위치는 그 유틸리티), CSV-011(유틸리티를 지목하지 않는 CLI 오류, 파일 전체 위치·CLI 문구 그대로), CSV-012(CLI 실행 불가), CSL-007(CLI 없음, 파일 전체 위치 하나)의 요약·예시는 `codes.yaml`.

동작:
1. 앱 시트 사본을 임시 폴더에 앱 폴더 기준 상대 경로대로 만든다. specs 트리에는 아무것도 쓰지 않는다.
2. 앱 시트 사본을 입력으로 CLI를 돌린다: `tailwindcss -i <사본> -o <임시>/tailwind-out.css`, 환경 `NODE_PATH=<node_modules>`. 명세 폴더에는 node_modules가 없어 `@import "tailwindcss"`가 풀리지 않으므로 `NODE_PATH`가 필요하다(기본값은 CLI가 든 `.bin`의 위 폴더).
3. **위치 변환**: CLI 오류에는 위치가 없다(`Error: Cannot apply unknown utility class \`bg-nosuch\``, 색 코드 섞임, 첫 오류에서 멈춤). 그래서 색 코드를 떼고 마지막 `Error: ` 줄에서 유틸리티 이름(`Cannot apply (unknown )?utility class \`…\``)을 꺼내, 모델이 가진 그 유틸리티의 모든 자리(`Utility.Pos`, file:line:col)로 옮긴다.
4. 그 유틸리티를 사본에서 같은 길이의 공백으로 지우고(위치 보존; `@apply`가 모두 비면 문장째 지움 — 빈 `@apply`는 CLI가 거부한다) 다시 돌린다. 한 번 돌 때마다 유틸리티가 하나 이상 지워지므로 끝난다. 그래서 첫 오류뿐 아니라 거부되는 유틸리티를 모두 위치와 함께 낸다.

설치(시스템 전역 설치 없이): 아무 폴더에서 `npm install @tailwindcss/cli tailwindcss`(Node 20+, 시험은 v22.21.1 + tailwindcss 4.3.5). 실행 파일은 `node_modules/.bin/tailwindcss`. 시트 하나 빌드 약 0.1초.
시험: 기본 `go test`는 가짜 CLI(셸 스크립트)로 돌고, 실제 CLI 시험은 `YONGOL_TAILWIND_CLI=<tailwindcss 경로>`일 때만 돈다.

## 레거시 처분

| 레거시 | 처분 | 까닭 |
|---|---|---|
| V-01 `name` 필수 | 버림 → manifest `metadata.name` | 서비스 이름은 시각 설정이 아니라 브랜드 메타데이터 |
| V-02 hex | CSV-003으로(색 함수도 허용) | Tailwind v4 기본 팔레트가 oklch() |
| V-03 typography 필수 필드 | 버림 | 글꼴·크기·굵기는 각각의 네임스페이스 토큰(`--font-*`, `--text-*`, `--font-weight-*`)이고 따로 선언해도 된다 |
| V-04 길이 | CSV-003으로 | |
| V-05 `{group.token}` 참조 | 버림 | 참조는 `@apply` 유틸리티 이름이고, 있는지는 CLI가 본다(CSV-010) |
| V-06 `##` 머리 중복 | 버림 | 산문 본문이 없다. 결정의 까닭은 CSS 주석으로 |
| V-07 모르는 component prop | 버림 | props는 React 컴포넌트 계약이었다. 컴포넌트 클래스는 유틸리티 묶음뿐 |
| XNV-01/02 `frontend.design` 경로·미선언 DESIGN.md | 버림 → CSL-001, CSP-010 | DESIGN.md는 읽지 않는다. style.css 자리는 앱 폴더(`yongol/<앱>/style.css`)이고, 다른 자리의 style.css는 CSP-010 |
| XVM-01~04 STML class의 색·반경·간격·글꼴 토큰 | 교차 규칙으로 바뀜 | STML class에는 컴포넌트 클래스만 |
| XVM-05 인라인 style의 hex | STML 단독(ST-)이 `style` 속성을 거부 | |
| XVM-06 `data-component`의 DESIGN.md 정의 | 교차 규칙(아래) | |
| XMV-10/11 죽은 색·글꼴 토큰 | 폐기(교차 판정이라 CSL 범위 밖) | 쓰임은 STML·컴포넌트 `.tsx`·`var()` 등 시트 밖을 봐야 안다 |
| XMV-12 죽은 컴포넌트 | 교차 규칙(아래) | |

## 옮겨 쓰기 (testdata)

| testdata | 원본 | 결과(`Check`) | CLI 빌드 |
|---|---|---|---|
| `legacy-manual/` | 레거시 manual-for-ai.md의 DESIGN.md 예시(MyApp) | check 0, CSL-004 lint 2(흰 글자 / #3B82F6 3.68:1, / #EF4444 3.76:1 — 원본 그대로 옮겨 드러난 실제 대비 미달) | 통과 |
| `nisabit-design/` | nisabit `yongol/frontend/DESIGN.md` + 그 파일이 넘긴 `manifest.frontend.theme` 표 | 0 | 통과 |
| `nisabit-web/` | nisabit `web/src/styles/tokens.css` + `app.css` 주요 컴포넌트(가장 최근의 실제 디자인, 대비 표 포함) | 0 | 통과 |
| `nisabit-v3/` | nisabit 생성 프런트의 Tailwind v3 `tailwind.config.js` + `index.css` (`.clari/repos/nisabit/bak/nisabit03/frontend`; `nisabit/web/`에는 v3 설정이 없고 순수 CSS 토큰이다) | CSL-005 lint 1(v3 `extend`라 기본 팔레트 유지) | 통과 |

CSS(부분집합)로 담기지 않는 결정:
- **브랜드 자산** — 서비스 이름(`name`), 버전, 로고, 브랜드 이미지(파비콘, 앱 아이콘, og 이미지) → manifest `metadata`.
- **변형 기본값**(`defaultVariant`, `defaultSize`) → 변형마다 완전한 클래스(`.btn-primary`)와 뒤에 선언한 크기 클래스(`.btn-sm`)로. 같은 층·같은 명시도에서 뒤 선언이 이기는 CSS 순서에 기댄다.
- **컴포넌트 props**(`variant`, `size`, `disabled` 타입 힌트) → 클래스 이름과 STML 속성(비활성은 `disabled:` 변형).
- **원시 → 의미 두 층 토큰**(`--gold-500` → `--color-primary`) → 의미 토큰 한 층의 리터럴로 접음.
- **테마 네임스페이스가 없는 값**: 지속 시간(`--duration-fast: 120ms` → 내장 `duration-120`), 테두리·링 두께(`border`, `outline-2` 내장), 조절 높이(`--control-height: 3rem` → `h-12`), 폭(`--width-*` → `--container-*`로 바꿔 `max-w-*`).
- **기본 요소 스타일**(`body`의 `word-break: keep-all`, `text-wrap`, `color-scheme`, `* { border-color }`) → `@layer base` 밖이라 컴포넌트 클래스(`.page-body`)나 생성기 몫.
- **자식·가상 요소 선택자**(`.alert > .icon`, `.divider::before`, `:has()`) → STML 구조에서 각 요소에 컴포넌트 클래스를 단다.
- **임의 배경**(`.auth-bg`의 `radial-gradient` 점무늬) → 버림(임의 값 금지).
- 산문 설명(적용 범위, 한계 보고, 대비 표) → CSS 주석, 대비는 CSL-004가 계산.

## manifest theme·metadata 정리안 (보고, manifest는 고치지 않았다)

- `manifest.Frontend.Theme`(shadcn 의미 색 9칸: primary, secondary, accent, destructive, muted, background, foreground, border, radius)는 **style.css `@theme`와 완전히 겹친다**(`--color-primary` … `--radius-md`). 레거시에서 두 곳에 나뉜 까닭은 DESIGN.md 색이 dead token 경고를 피하려던 우회였다(nisabit DESIGN.md "v0.7.52 한계"). 제안: `frontend.theme`를 없애고 색·반경은 style.css만 정한다. 남겨 두는 동안은 교차 lint로 "theme가 있으면 style.css의 같은 토큰과 값이 다르다/theme는 무시된다"를 알린다.
- `manifest.Frontend.Design`(DESIGN.md 경로)은 없앤다: style.css 자리는 앱 폴더(`yongol/<앱>/style.css`)다.
- `manifest.Metadata`의 브랜드 자산: `title`(화면 이름, 없으면 name), `logo`(파생 원본, 프런트엔드가 켜졌으면 필수), `images`(이름이 정해진 브랜드 이미지 폴더, specs 기준 경로. 없는 크기는 logo에서 파생). 아직 없는 것: `theme_color`(브라우저 UI 색 — style.css 토큰 이름을 가리키게 해 값의 SSOT를 하나로).
- 앱마다 브랜드 색이 다르면 각 앱의 style.css가 맡는다.

## 교차 규칙 (구현하지 않음)

| 대조 | 규칙 | 수준 |
|---|---|---|
| STML ↔ style | STML `class`의 각 이름이 그 앱 시트의 컴포넌트 클래스다(STML 문서의 X-CS-01). 유틸리티 꼴은 STML 단독 STP-007이 이미 거부하고, 이름 목록은 `Sheet.Components`가 준다 | check |
| STML ↔ style | 컴포넌트 클래스 이름이 STML의 class 꼴(STP-007: Tailwind 유틸리티 낱말 `flex`·`hidden`…, 이름공간 접두 `p-`·`bg-`·`text-`…)에 걸려 어느 화면도 쓸 수 없다. 낱말·접두 목록은 STML이 갖고 있어 style 단독(CSV-007은 kebab-case만)으로 두지 않았다 | check |
| STML ↔ style | 어느 STML 페이지·레이아웃 class도, 사이트 컴포넌트 구현(`.tsx`, 공유 모듈 `_*.ts(x)`) 글도 쓰지 않는 컴포넌트 클래스 | lint (XMV-12 후속, CSSTL-001. 구현은 글에 클래스 이름이 낱말로 나오면 쓴 것으로 본다) |
| STML ↔ style | 한 요소에 같은 속성 그룹을 다투는 컴포넌트 클래스 둘(`btn-primary btn-danger`) | lint |
| STML ↔ style | 한 요소의 클래스 조합으로 생기는 배경·글자색 쌍의 대비(CSL-004를 조합으로 넓힘) | lint |
| manifest ↔ style | 프런트가 꺼져 있는데(`frontend.enabled: false`) style.css가 있다, 켜져 있는데 없다 | lint |
| manifest ↔ style | `frontend.theme`가 있고 style.css의 같은 토큰과 값이 다르다(정리 전까지) | lint |
| manifest ↔ style | `frontend.design`이 있다(더 이상 읽지 않음) | lint |
