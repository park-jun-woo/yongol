# style.css 문법서

`style.css`는 시각 설정(디자인 토큰과 컴포넌트 클래스)의 SSOT다. 형식은 **Tailwind CSS v4 CSS 방식의 부분집합**이다: 표준 Tailwind v4 문법 중 아래에 적은 것만 읽고, 나머지는 진단하고 건너뛴다(조용히 버리지 않는다). Tailwind가 만든 CSS는 산출물이지 SSOT가 아니다.

- 검사: `yongl style check <style.css 또는 명세 폴더>`. 규칙 목록은 `yongl style codes`, 코드 설명은 `yongl explain <코드>`.
- 진단 코드: `CSP-*`(파싱, check), `CSV-*`(검증, check), `CSL-*`(lint, 권고). check가 하나라도 있으면 생성을 막는다.

## 파일 위치

| 파일 | 담는 것 |
|---|---|
| 앱 시트: `yongol/<앱>/style.css` | `@import "tailwindcss";`, `@custom-variant dark`(선택), 그 앱의 모든 토큰(`@theme`), 모든 컴포넌트 클래스(`@layer components`) |

- 앱마다 앱 폴더(`yongol/<앱>/`)에 시트 **하나**를 둔다. 시트는 그 앱 안에서 완결된다: 앱끼리 나눠 쓰는 공용 시트도, 다른 시트를 덮어쓰는 시트도 없다. 두 앱이 같은 토큰을 쓰면 각 시트에 적는다.
- 앱 시트가 없으면 CSP-001이다.
- 읽지 않는 시트는 조용히 버리지 않는다: 앱 폴더의 `frontend/`나 그 아래 frontend 폴더에 있는 `style.css`는 CSP-010이다(내용을 앱 시트로 옮긴다).
- 레거시 `DESIGN.md`(`frontend/`나 그 아래 frontend 폴더)는 더 이상 읽지 않는다(CSL-001). 내용을 `style.css`로 옮기고, 서비스 이름·로고·브랜드 이미지 같은 브랜드 자산은 manifest `metadata`(`title`, `logo`, `images`)로 옮긴다.

## 전체 구조

앱 시트의 최상위에는 네 가지 문장과 주석만 온다. 순서는 `@import`가 맨 앞이고, 나머지는 자유다(보통 아래 순서).

```css ok
/* App sheet: yongol/<app>/style.css */
@import "tailwindcss";

@custom-variant dark (&:where(.dark, .dark *));

@theme {
  --color-*: initial;
  --color-primary: #ff6f0f;
  --color-on-primary: #1c1b17;
  --color-surface: #ffffff;
  --color-surface-dark: #111827;
  --color-ink: #111827;
  --color-ink-dark: #f9fafb;

  --font-sans: "Pretendard", system-ui, sans-serif;
  --text-lg: 1.125rem;
  --text-lg--line-height: 1.6;
  --font-weight-bold: 700;

  --radius-lg: 12px;
  --breakpoint-md: 48rem;
}

@layer components {
  .page { @apply bg-surface text-ink dark:bg-surface-dark dark:text-ink-dark px-4 md:px-8 font-sans; }
  .btn-primary { @apply rounded-lg bg-primary px-4 py-2 text-lg font-bold text-on-primary hover:bg-primary/90; }
}
```

| 최상위 문장 | 뜻 |
|---|---|
| `@import "tailwindcss";` | Tailwind 가져오기. 이것 하나만 |
| `@custom-variant dark (...);` | 다크 모드 전환 방식(선택) |
| `@theme { ... }` | 토큰. 여러 개 써도 된다 |
| `@layer components { ... }` | 컴포넌트 클래스. 여러 개 써도 된다 |
| `/* ... */` | 주석. 어디에나 둘 수 있다. 결정의 까닭은 주석으로 적는다 |

그 밖의 최상위 문장은 모두 CSP-003이다: 일반 규칙(`div { }`, `:root { }`, `.x { }`), `@utility`, 최상위 `@apply`, `@media`, `@container`, `@supports`, `@variant`, `@keyframes`, `@font-face`, `@tailwind`, `@config`, `@plugin`, `@source`, `@reference`, `@charset`, `@layer base`·`utilities`·`theme`, 층 순서 문장 `@layer a, b;`. at-rule 이름은 대소문자를 가리지 않는다.

## @import

```
@import "tailwindcss";
```

- 따옴표로 싼 경로 하나와 `;`. `url()`, 미디어 쿼리, `layer()`·`prefix()`·`source()`·`theme()` 옵션, 블록은 CSP-004. `;`가 없으면 CSP-002.
- 앱 시트는 `@import "tailwindcss";` 하나만, 맨 앞에(CSV-001). 다른 파일은 import하지 않는다.

## @custom-variant dark

다크 모드를 쓰지 않거나 시스템 설정(`prefers-color-scheme`)을 따르면 선언하지 않는다. 클래스나 속성으로 전환하려면 Tailwind v4 다크 모드 문서의 두 꼴 중 하나를 **한 번** 쓴다:

```
@custom-variant dark (&:where(.dark, .dark *));                              ← <html class="dark">
@custom-variant dark (&:where([data-theme=dark], [data-theme=dark] *));      ← <html data-theme="dark">
```

- 공백과 속성 따옴표(`[data-theme="dark"]`)는 무시하고 비교한다. `;`로 끝난다(없으면 CSP-002).
- 블록 꼴(`@custom-variant dark { ... }`), `dark`가 아닌 이름, 다른 선택자(`&:is(.dark *)`), 두 번째 선언은 CSP-008.
- 선언했으면 컴포넌트에 `dark:` 유틸리티를 하나 이상 쓴다(없으면 CSL-006).

## @theme (토큰)

```
@theme {
  --<네임스페이스>-<키>: <값>;
  --<네임스페이스>-<키>--<하위 속성>: <값>;
  --<네임스페이스>-*: initial;        ← 네임스페이스 초기화
  --*: initial;                       ← 모든 네임스페이스 초기화
}
```

- 옵션 없는 블록만: `@theme inline`·`static`·`default`·`reference`는 CSP-005. 블록이 없으면 CSP-005.
- 안에는 사용자 정의 속성 선언만 온다. 일반 속성(`color: red;`), `@keyframes` 등 at-rule, 중첩 규칙, `:` 없는 선언, 블록 값, 빈 값은 CSP-005. 블록의 마지막 선언은 `;`를 생략해도 된다.
- 같은 시트에 같은 토큰 두 번은 CSV-004.
- 값은 **리터럴**이다. 다른 변수를 가리키는 `var(--x)`, `theme(...)`는 CSV-003. 그래서 `@theme inline`도 필요 없다.
- 이름은 가장 긴 네임스페이스로 나눈다: `--font-weight-bold`는 `font-weight` 네임스페이스의 `bold`. 키는 소문자 kebab-case(`[a-z0-9]+(-[a-z0-9]+)*`, 숫자 시작 허용: `2xl`). 네임스페이스 밖 이름(`--brand`), 키 없음(`--color`), 대문자 키는 CSV-002.

### 네임스페이스와 값 꼴 (CSV-002, CSV-003)

| 네임스페이스 | 만드는 유틸리티(예) | 값 꼴 |
|---|---|---|
| `color` | `bg-*`, `text-*`, `border-*`, `ring-*` … | 색: hex 3·4·6·8자리, `rgb() rgba() hsl() hsla() hwb() lab() lch() oklab() oklch() color()`, `transparent`, `currentcolor`. 색 이름(`red`, `white`)은 안 된다 |
| `font` | `font-*`(글꼴 모음) | 아무 리터럴(`"Pretendard", sans-serif`) |
| `text` | `text-*`(글자 크기) | 길이 |
| `font-weight` | `font-*`(굵기) | 수(`700`) |
| `tracking` | `tracking-*` | 길이(`-0.01em`) |
| `leading` | `leading-*` | 수, 길이, % |
| `tab-size` | `tab-*` | 정수 |
| `breakpoint` | `sm:` `md:` … 변형 | 길이 |
| `container` | `@md:` 변형, `max-w-*` | 길이 |
| `spacing` | `p-*`, `m-*`, `gap-*`, `w-*` … | 길이 |
| `radius` | `rounded-*` | 길이 |
| `blur` | `blur-*` | 길이 |
| `perspective` | `perspective-*` | 길이 |
| `zoom` | `zoom-*` | 수, % |
| `aspect` | `aspect-*` | 비율 `16 / 9` 또는 수 |
| `shadow`, `inset-shadow`, `drop-shadow`, `text-shadow` | `shadow-*` … | 아무 리터럴 |
| `ease`, `animate` | `ease-*`, `animate-*` | 아무 리터럴 |
| `default` | 기본값(`--default-font-family` 등) | 아무 리터럴 |

- **길이**: `0` 또는 수+단위(`px rem em % vw vh dvh svh lvh ch ex lh cqw cqh vmin vmax`). 단위 없는 `16`은 길이가 아니다.
- **키 없이 써도 되는 네임스페이스**: `spacing`(모든 간격 유틸리티의 기준 단위, `--spacing: 0.25rem`), `radius`, `shadow`, `inset-shadow`, `drop-shadow`, `text-shadow`, `blur`(키 없는 유틸리티 `rounded`, `shadow`, `blur`의 값).
- **하위 속성** `--<ns>-<키>--<하위>`: `text`는 `line-height`(수·길이·%), `letter-spacing`(길이), `font-weight`(수). `font`는 `font-feature-settings`, `font-variation-settings`(아무 리터럴). 그 밖은 CSV-002.
- **초기화**: 값은 `initial`만(CSV-003). 앱 시트는 `--color-*: initial;`(또는 `--*: initial;`)로 Tailwind 기본 팔레트를 끄기를 권한다(없으면 CSL-005). 그래야 `bg-red-500` 같은 토큰 밖 색을 쓸 수 없다.

### 크기 순서

- 기준점·컨테이너는 한 단위로 쓴다(`px`와 `rem`을 섞으면 CSV-005; 단위 없는 `0`은 괜찮다). 크기 이름 순서(`3xs < 2xs < xs < sm < md < lg < xl < 2xl < … < 9xl`)와 값 순서가 같아야 한다(CSV-006, px·rem만 비교, 1rem = 16px).
- `radius`·`text`·`blur`·`spacing`도 크기 이름과 값 순서가 같기를 권한다(CSL-002). `base`는 `md` 자리다.

```css ok
@import "tailwindcss";

@theme {
  --color-*: initial;
  --color-ink: oklch(0.21 0.02 264);
  --color-paper: hsl(40 33% 98%);
  --color-line: rgb(0 0 0 / 0.1);

  --spacing: 0.25rem;
  --radius: 0.375rem;
  --radius-sm: 0.25rem;
  --radius-lg: 0.75rem;

  --text-sm: 0.875rem;
  --text-base: 1rem;
  --text-base--line-height: 1.5;
  --text-2xl: 1.5rem;
  --text-2xl--letter-spacing: -0.01em;
  --leading-tight: 1.25;
  --tracking-wide: 0.025em;
  --font-weight-medium: 500;
  --font-mono: ui-monospace, monospace;

  --breakpoint-sm: 40rem;
  --breakpoint-md: 48rem;
  --breakpoint-lg: 64rem;
  --container-md: 28rem;

  --shadow-card: 0 1px 2px rgb(0 0 0 / 0.08);
  --aspect-video: 16 / 9;
  --ease-snappy: cubic-bezier(0.2, 0, 0, 1);
}

@layer components {
  .card { @apply rounded-lg border border-line bg-paper p-4 text-ink shadow-card; }
  .card-title { @apply text-2xl font-medium leading-tight tracking-wide; }
  .card-body { @apply text-base sm:text-sm; }
  .code { @apply font-mono text-sm rounded-sm; }
  .media { @apply aspect-video rounded ease-snappy md:max-w-md lg:p-8; }
}
```

## @layer components (컴포넌트 클래스)

```
@layer components {
  .<이름> { @apply <유틸리티> <유틸리티> ...; }
}
```

- 층 이름은 `components` 하나. 블록 없는 `@layer`나 다른 층은 CSP-003.
- 선택자는 **클래스 하나**(`.이름`). `.a .b`, `.a:hover`, `.a, .b`, `.a.b`, `.a > .b`, `#id`, `div`, `&`는 CSP-006. 상태·반응형·다크는 선택자가 아니라 `@apply`의 변형으로 쓴다.
- 이름은 소문자 kebab-case, 글자로 시작(`.btn-primary`, `.card2`). `.btnPrimary`, `.btn_primary`, BEM `.btn--primary`는 CSV-007. 같은 이름 두 번은 CSV-008.
- 본문은 **`@apply` 하나**. CSS 속성(`padding: 1rem;`), 중첩 규칙, 둘째 `@apply`, `@apply` 블록, `@apply` 없음은 CSP-007. 유틸리티 없는 `@apply ;`는 CSP-009. `;`는 생략해도 된다.
- 이 이름들이 STML `class`에 쓸 수 있는 어휘 전부다(STML에는 유틸리티를 쓰지 않는다).

### @apply 유틸리티

- 공백(과 주석)으로 나눈다. `px-0.5`처럼 점이 든 것도 유틸리티 하나다.
- 변형 접두사는 `:`로 잇는다: `hover:`, `focus:`, `focus-visible:`, `active:`, `disabled:`, `aria-invalid:`, `md:`, `max-md:`, `@md:`, `dark:`, `dark:hover:` …
- 불투명도 수식자 `bg-primary/90`, 음수 `-mt-2`, 중요 표시 `!font-bold` 또는 `font-bold!`.
- 유틸리티는 내장 유틸리티이거나 토큰이 만든 것이어야 한다(`--color-brand` → `bg-brand`, `text-brand`). 있는지는 Tailwind CLI 빌드가 본다(아래).
- **임의 값·속성·변형 금지**(CSV-009): `p-[13px]`, `bg-[#123456]`, `[mask-type:luminance]`, `bg-(--x)`, `[&>*]:p-2`, `data-[open]:block`. 필요한 값은 `@theme` 토큰으로 선언하고 그 유틸리티를 쓴다.
- 한 `@apply`에 같은 유틸리티 두 번은 CSL-003.
- 한 컴포넌트 안의 `bg-<색>`과 `text-<색>`은 WCAG AA 대비(4.5:1, 큰 글자 3:1)를 맞추기를 권한다(CSL-004). 변형 맥락(`hover`, `dark` …)마다 따진다. `disabled` 맥락은 면제.

```css ok
@import "tailwindcss";

@custom-variant dark (&:where([data-theme=dark], [data-theme=dark] *));

@theme {
  --color-*: initial;
  --color-brand: #1d4ed8;
  --color-on-brand: #ffffff;
  --color-danger: #b91c1c;
  --color-field: #ffffff;
  --color-field-dark: #1f2937;
  --color-text: #111827;
  --color-text-dark: #f9fafb;
}

@layer components {
  /* variants: state, responsive, dark, aria; opacity modifier and important */
  .btn {
    @apply inline-flex items-center gap-2 rounded-md px-4 py-2 font-semibold
      focus-visible:outline-2 disabled:opacity-50 md:px-6;
  }
  .btn-brand { @apply bg-brand text-on-brand hover:bg-brand/90 dark:bg-brand/80; }
  .input {
    @apply w-full rounded-md border px-3 py-2 bg-field text-text
      dark:bg-field-dark dark:text-text-dark aria-invalid:border-danger -mt-px !shadow-none;
  }
}
```

## 앱이 여럿일 때

앱마다 자기 시트를 따로 둔다. 다른 앱의 시트를 `@import`하거나 덮어쓰지 않는다. 브랜드 색·기준점이 다른 앱은 그 값을 자기 시트에 적고, 같은 컴포넌트 클래스가 필요하면 시트마다 선언한다. 아래는 `yongol/admin/style.css` 하나로 완결된 앱 시트다.

```css ok
/* App sheet: yongol/admin/style.css, self-contained. */
@import "tailwindcss";

@theme {
  --color-*: initial;
  --color-brand: #7c2d12;
  --color-on-brand: #ffffff;
  --breakpoint-md: 48rem;
  --breakpoint-lg: 80rem;
}

@layer components {
  .btn-primary { @apply bg-brand text-on-brand px-4 py-2 md:px-6 lg:px-8; }
}
```

## Tailwind CLI 빌드 검증

`@apply`의 유틸리티가 실제로 있는지는 Go가 아니라 공식 Tailwind v4 CLI(`@tailwindcss/cli`)로 빌드해 확인한다. CLI는 `yongl style check --tailwind <node_modules/.bin/tailwindcss>` 또는 환경 변수 `YONGOL_TAILWIND_CLI`로 준다(설치: 아무 폴더에서 `npm install @tailwindcss/cli tailwindcss`, Node 20+).

- CLI를 주지 않으면 빌드를 건너뛰고 CSL-007(lint) 하나를 낸다.
- 모르는 유틸리티·변형(`bg-nosuch`, 오타 `hovr:`)은 그 유틸리티 위치의 CSV-010. 유틸리티를 지목하지 않는 CLI 오류는 CSV-011, CLI를 실행할 수 없으면 CSV-012.
- 빌드는 임시 폴더의 사본으로 하고 specs에는 아무것도 쓰지 않는다. 파싱에 check 진단이 있으면 검사·빌드를 하지 않는다.

## 자주 틀리는 것

옛 형식이나 Tailwind 전체 문법을 그대로 쓰면 걸린다. 왼쪽은 틀린 꼴, 오른쪽은 바른 꼴이다.

| 틀린 꼴 | 코드 | 바른 꼴 |
|---|---|---|
| `DESIGN.md`의 YAML 앞머리 토큰 | CSL-001 | `style.css`의 `@theme` 토큰 |
| 앱 폴더 `frontend/`의 `style.css` | CSP-010 | 앱 폴더의 `style.css`(`yongol/<앱>/style.css`) |
| `@tailwind base; @tailwind components;` (v3) | CSP-003 | `@import "tailwindcss";` |
| `tailwind.config.js`의 `theme.extend` (v3) | — | `@theme { --color-*: initial; ... }` |
| `:root { --brand: #f60; }` | CSP-003 | `@theme { --color-brand: #f60; }` |
| `@theme inline { --color-primary: var(--brand); }` | CSP-005, CSV-003 | `@theme { --color-primary: #ff6f0f; }` |
| `--color-primary: orange;` (색 이름) | CSV-003 | `--color-primary: #ffa500;` |
| `--radius-lg: 12;` (단위 없음) | CSV-003 | `--radius-lg: 12px;` |
| `--brand-primary: #f60;` (네임스페이스 밖) | CSV-002 | `--color-brand-primary: #f60;` |
| `--color-Primary: #f60;` (대문자 키) | CSV-002 | `--color-primary: #f60;` |
| `--breakpoint-sm: 640px; --breakpoint-md: 48rem;` | CSV-005 | 한 단위로: `40rem`, `48rem` |
| `.btn:hover { @apply bg-primary/90; }` | CSP-006 | `.btn { @apply hover:bg-primary/90; }` |
| `.btn { padding: 1rem; }` | CSP-007 | `.btn { @apply p-4; }` |
| `.btn { @apply px-4; @apply py-2; }` | CSP-007 | `.btn { @apply px-4 py-2; }` |
| `@media (min-width: 48rem) { ... }` | CSP-003 | `@apply md:px-8;` |
| `@utility tab-4 { tab-size: 4; }` | CSP-003 | 토큰(`--tab-size-4: 4;`)과 그 유틸리티 |
| `@apply p-[13px] bg-[#123];` | CSV-009 | 토큰을 선언하고 `p-<키>`, `bg-<키>` |
| `@custom-variant dark (&:is(.dark *));` | CSP-008 | `@custom-variant dark (&:where(.dark, .dark *));` |
| 다른 앱의 시트를 `@import "../web/style.css";` | CSV-001 | 필요한 토큰·컴포넌트를 자기 앱 시트에 선언 |
| `.btnPrimary`, `.btn--primary` | CSV-007 | `.btn-primary` |
| `@layer base { body { ... } }` | CSP-003 | Tailwind preflight에 맡기거나 컴포넌트 클래스(`.page-body`) |

예: 아래는 바른 꼴이 아니다(CSP-006, CSP-007).

```css
@layer components {
  .btn:hover { @apply bg-primary/90; }
  .card { padding: 1rem; }
}
```

CSS로 담지 않는 결정: 서비스 이름·로고·브랜드 이미지(파비콘, 앱 아이콘, og 이미지)는 manifest `metadata`, 컴포넌트 props·기본 변형은 클래스 이름(`.btn-primary`, `.btn-sm`)과 CSS 선언 순서, 자식·가상 요소 선택자는 STML 구조에서 각 요소에 컴포넌트 클래스를 단다. 두 층 토큰(`--gold-500` → `--color-primary`)은 의미 토큰 한 층의 리터럴로 접는다.
