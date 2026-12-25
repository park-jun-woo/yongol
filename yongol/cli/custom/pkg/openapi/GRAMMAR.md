# OpenAPI 문법서

yongol이 읽는 OpenAPI 파일을 처음부터 바르게 쓰기 위한 안내다. 검사는 `yongl openapi check <openapi.yaml 또는 명세 폴더>`, 진단 코드 목록은 `yongl openapi codes`, 코드 하나의 설명은 `yongl explain OAV-001`로 본다.

## 1. OpenAPI가 정하는 것

OpenAPI는 백엔드 API 계약이다. endpoint마다 경로·메서드, 매개변수, 요청 본문 스키마, 응답 코드와 응답 스키마, 보안 요구를 정한다. 다른 SSOT가 이것을 기준으로 맞춘다.

### 통문 인가 대상 목록

v1.2.2부터 `yongl gen yongol artifacts`로 HTTP 백엔드를 생성하면 `artifacts/authz.json`에 OpenAPI 작업이 경로·메서드 순으로 기록된다. 서비스마다 이 파일을 통문에 공급한다. 통문은 인증 후 실제 요청과 일치한 작업을 찾아 RoleMan에 인가를 요청한다. 목록 자체에는 허용 여부나 사용자 권한이 없다.

```json
{
  "schema": "yongol-authz/v1",
  "service": "pushman",
  "operations": [
    {"method": "GET", "path": "/pushman/", "operation_id": "ManagePage"}
  ]
}
```

- `service`는 프로젝트의 `metadata.name`이다. 여러 app의 작업도 이 서비스 이름 아래 모인다.
- `path`는 생성된 HTTP 라우터의 `route_prefix`와 OpenAPI 경로를 결합한다. `{id}` 같은 변수와 마지막 슬래시를 보존한다. `method`는 대문자이고 `operation_id`는 `operationId` 원문이다.
- `security: []` 작업도 기록한다. `x-yongol-observe` 관측 항목, AsyncAPI 채널, OpenCLI 명령은 목록에 포함하지 않는다. 관측 경로와 WSS 연결은 통문에서 별도로 처리한다.
- 같은 출력 폴더에서 다시 생성하면 제거한 작업은 사라진다. HTTP 작업이 없는 프로젝트에는 파일을 생성하지 않는다. 배포 때 성공한 생성 결과만 반영하고 이전 목록도 함께 교체한다.

### 다른 명세와의 관계

| 맞대는 SSOT | 무엇을 맞추나 |
|---|---|
| Features | 같은 app 안에서: features `op`마다 같은 `operationId`가 그 app의 OpenAPI에 있고, OpenAPI `operationId`마다 features op가 있다. op의 메서드·경로가 그 operation의 메서드·경로와 같다(경로 변수 이름은 무시, app `route_prefix`·`servers` 경로 접두사 허용). `public: true` op는 `security: []` |
| TANGDOWN | `request` 필드가 operation 매개변수·요청 본문 속성이다. `response`.`JSON` do 인자 객체의 최상위 키가 2xx 응답 스키마 속성이다. 거절(NotFound→404 등) 상태가 그 operation 응답에 선언돼 있다 |
| STML | 화면이 부르는 op(`data-fetch`는 GET, `data-action`은 GET이 아님), `data-in` 이름(경로·쿼리 매개변수, action은 요청 본문 필드), `data-out` 결과(2xx 응답 필드), 값 형, 컴포넌트 계약의 `$ref` 스키마가 OpenAPI에 맞는다(`pkg/st-oa`) |
| Manifest | `backend.rate_limit`의 키가 `operationId`다. app의 `route_prefix`가 그 app 라우트의 접두사다. `backend.auth.type: tongmun`이면 모든 operation이 통문 헤더를 선언한다("통문 인증의 operation") |

op가 어느 app에 속하는지는 그 `operationId`를 가진 OpenAPI 파일(그 app 폴더의 것)이 정한다. 요청 검증 결정(`required`, `maxLength`, `pattern`, `enum` 등)도 OpenAPI 스키마가 맡는다(STML·TANGDOWN에 다시 쓰지 않는다). 위 교차 대조는 이 패키지가 하지 않는다. 이 패키지는 파일 하나를 단독으로 읽고 검사하고, app끼리의 규칙 하나(OAV-008, `CheckApps`)만 여러 파일을 함께 본다.

## 2. 파일 위치

app마다 하나, 고정 위치 `yongol/<app>/api/openapi.yaml`이다(폴더가 app이다, manifest GRAMMAR.md "파일 위치와 specs 배치"). manifest는 이 경로를 적지 않는다.

- 파일이 없으면 그 app은 OpenAPI가 없는 것으로 보고 이 패키지는 진단하지 않는다. 경로가 폴더이거나 읽을 수 없으면 OAP-001.
- 두 app이 같은 `operationId`를 쓰면 OAV-008이다(이름 순으로 뒤 app의 operationId 자리에). 한 백엔드가 모든 app을 서비스하고 `operationId`가 생성 핸들러와 features op의 이름이기 때문이다.
- `$ref`로 나눈 조각 파일은 아무 곳에나 둘 수 있다(관례: `<app>/api/common/*.yaml`). 경로는 `$ref`를 쓴 파일 기준 상대 경로다.

```
yongol/
├── manifest.yaml
├── admin/api/openapi.yaml
└── public/api/openapi.yaml
```

파일은 YAML로 쓴다(JSON도 읽는다).

## 3. 읽는 방식

1. 최상위 `openapi` 값을 먼저 읽어 그 버전의 규칙 세트를 고른다. 지금 규칙 세트가 있는 버전은 `3.1.0` 하나다. 그 밖의 값이거나 `openapi`가 없으면 OAP-005 하나만 내고 그 파일은 적재·검사하지 않는다(6절).
2. kin-openapi(v0.153)로 적재한다. 모든 요소의 원문 위치를 기록해 진단을 `파일:줄:열`에 놓는다. 열은 바이트로 센다(한글 한 글자는 3열). 외부 `$ref` 파일 안의 진단은 그 파일의 줄·열이다.
3. `$ref`는 같은 파일 안(`#/...`)과 로컬 파일만 푼다. 원격(`http(s)://`)은 받지 않고 OAP-003.
4. 적재는 첫 오류에서 멈춘다. 적재 오류(OAP-001~004)가 있으면 그 파일의 다른 진단은 나오지 않으니 고친 뒤 다시 검사한다.
5. 적재되면 3.1.0 규칙 세트를 돌린다: kin-openapi의 문서 검증을 OpenAPI 3.1·JSON Schema 2020-12 의미로(어긋난 곳마다 OAV-001), `x-yongol`로 시작하는 확장 키 검사(OAV-002), kin-openapi가 보지 않는 경로 매개변수 검사(OAV-003·004)와 `required` 대조(OAV-005), 오류 응답 본문 검사(OAV-006·007), 요청 본문 필드 린트(OAL-001·002).

OAP·OAV 진단은 check 수준이다. 하나라도 있으면 생성하지 않는다. OAL 진단은 lint 수준이라 생성을 막지 않는다.

## 4. 전체 구조

```yaml ok
openapi: 3.1.0
info:
  title: Shop API
  version: "1.0.0"
servers:
  - url: /api
security:
  - bearerAuth: []
tags:
  - name: users
paths:
  /users:
    get:
      operationId: ListUsers
      tags: [users]
      parameters:
        - name: page
          in: query
          schema: {type: integer, minimum: 1, default: 1}
      responses:
        "200":
          description: users
          content:
            application/json:
              schema:
                type: array
                items: {$ref: '#/components/schemas/User'}
    post:
      operationId: CreateUser
      tags: [users]
      requestBody:
        required: true
        content:
          application/json:
            schema: {$ref: '#/components/schemas/NewUser'}
      responses:
        "201":
          description: created
          content:
            application/json:
              schema: {$ref: '#/components/schemas/User'}
        "409": {$ref: '#/components/responses/Error'}
  /users/{id}:
    parameters:
      - name: id
        in: path
        required: true
        schema: {type: integer, format: int64}
    get:
      operationId: GetUser
      tags: [users]
      responses:
        "200":
          description: one user
          content:
            application/json:
              schema: {$ref: '#/components/schemas/User'}
        "404": {$ref: '#/components/responses/Error'}
  /login:
    post:
      operationId: Login
      security: []
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [email, password]
              properties:
                email: {type: string, format: email}
                password: {type: string, minLength: 8}
      responses:
        "200":
          description: token
          content:
            application/json:
              schema:
                type: object
                required: [access_token]
                properties:
                  access_token: {type: string}
        "401": {$ref: '#/components/responses/Error'}
components:
  securitySchemes:
    bearerAuth:
      type: http
      scheme: bearer
      bearerFormat: JWT
  schemas:
    NewUser:
      type: object
      required: [email, name]
      properties:
        email: {type: string, format: email, maxLength: 255}
        name: {type: string, maxLength: 50}
    User:
      type: object
      required: [id, email, name, status]
      properties:
        id: {type: integer, format: int64}
        email: {type: string}
        name: {type: string}
        status: {type: string, enum: [active, banned]}
        bio: {type: [string, "null"]}
        created_at: {type: string, format: date-time}
    Error:
      type: object
      required: [error, code]
      properties:
        error: {type: string}
        code: {type: string}
  responses:
    Error:
      description: error
      content:
        application/json:
          schema: {$ref: '#/components/schemas/Error'}
```

### 최상위 키

| 키 | 필수 | 뜻 |
|---|---|---|
| `openapi` | 예 | 버전 문자열. `3.1.0`으로 쓴다(그 밖은 OAP-005) |
| `info` | 예 | `title`(필수), `version`(필수, 문자열), `summary`, `description`, `license`(`identifier`에 SPDX 식) |
| `paths` | | 경로 → path item. 3.1에서는 생략할 수 있지만 API가 있으면 여기에 쓴다 |
| `components` | | `schemas`, `responses`, `parameters`, `requestBodies`, `headers`, `securitySchemes`, `examples`, `links`, `callbacks` |
| `servers` | | `url`의 경로 부분(예: `/api`)은 라우트 접두사로 본다 |
| `security` | | 전역 보안 요구. operation의 `security`가 덮는다 |
| `tags`, `externalDocs` | | 문서용 |
| `webhooks`, `jsonSchemaDialect` | | 3.1 키. kin-openapi가 읽고 검증한다. yongol의 생성·교차 대조는 아직 쓰지 않는다 |
| `x-*` | | 작성자 확장(7절) |

### path item과 operation

- 경로 키는 `/`로 시작한다. 경로 변수는 `{id}`로 쓰고, 그 operation(또는 path item의 `parameters`)에 `in: path`, `required: true`인 같은 이름 매개변수가 정확히 있어야 한다.
- 한 경로에 같은 이름을 두 번 쓰지 않는다(`/teams/{id}/members/{id}`는 OAV-003). `/teams/{teamID}/members/{memberID}`처럼 매개변수마다 이름을 따로 둔다.
- 같은 HTTP 메서드의 경로들은 앞 마디가 같으면 같은 자리의 매개변수 이름도 같아야 한다. `GET /users/{id}`와 `GET /users/{userId}/posts`(또는 `{ID}`)는 OAV-004다. 생성되는 gin 라우터는 메서드마다 트리 하나를 두고 한 자리에 매개변수 이름 하나만 받아서, 이름이 다르면 서버가 기동하며 panic한다. 고정 마디로 갈리는 경로(`/users/me`와 `/users/{id}`), 메서드가 다른 경로는 괜찮다.
- path item 키: `get`, `put`, `post`, `delete`, `patch`, `head`, `options`, `trace`, `parameters`, `summary`, `description`, `servers`.
- operation 키: `operationId`, `summary`, `description`, `tags`, `parameters`, `requestBody`, `responses`, `security`, `deprecated`, `callbacks`, `servers`, `externalDocs`, `x-yongol-token-type`.
- **모든 operation에 `operationId`를 둔다.** PascalCase이고 features `op` 이름과 같다(`ListUsers`, `CreateUser`). 파일 안에서 고유하다(겹치면 OAV-001). 이 패키지는 빠진 `operationId`를 진단하지 않지만 교차 대조는 이 이름으로만 맞춘다.
- 매개변수 `in`: `path`, `query`, `header`, `cookie`. 매개변수는 `schema`나 `content` 중 하나만 쓴다(둘 다면 OAP-004).

### 응답

- `responses`는 3.1에서 생략할 수 있어 단독 검사가 진단하지 않지만, TANGDOWN·STML이 응답에 맞추므로 operation마다 쓴다. 쓰면 응답 코드가 하나 이상 있어야 한다. 키는 따옴표 친 문자열(`"200"`, `"404"`)이나 `default`, `2XX` 꼴이다.
- 응답마다 `description`이 필수다(`{$ref: ...}`로 components 응답을 쓰면 그쪽에 있으면 된다).
- 본문이 있으면 `content: {application/json: {schema: ...}}`. 본문 없는 성공(`204`)은 `description`만 쓴다.
- 오류 응답(400, 401, 403, 404, 409 …)도 실제로 돌려주는 것은 선언한다. TANGDOWN 거절과, STML에서 action 결과를 받는 컴포넌트가 여기에 맞춘다.
- 오류 응답(400~599의 상태, `4XX`·`5XX`, `default`)에는 `content: {application/json: {schema: ...}}`를 둔다. 생성 서버는 오류를 늘 JSON 본문 `{code, error, details?}`로 보내므로, 본문 없이 선언하면 계약(본문 없음)과 실제(JSON 본문)가 어긋난다(OAV-006, 응답 자리). `$ref` 응답은 그것을 쓰는 operation마다 본다.
- 그 오류 본문 스키마(`$ref`를 따라간 것, `allOf` 구성원 포함)는 `code`·`error`를 `type: string` 속성으로 두고 `required`에 넣는다. 응답 형이 선언하지 않은 필드는 버려지므로 빠지면 실제 응답에서 그 필드가 사라진다(OAV-007, 속성이 없으면 스키마 자리, 있으면 속성 자리). 여러 응답이 함께 쓰는 스키마는 필드마다 한 번만 낸다. `details`는 요구하지 않는다. 4절의 `components.responses.Error`처럼 한 곳에 두고 `$ref`로 쓰면 된다.

### 스키마 (OpenAPI 3.1 Schema Object = JSON Schema 2020-12)

- `type`: `string`, `integer`, `number`, `boolean`, `array`, `object`, `null` 중 하나, 또는 그 목록. null을 허용하면 `type: [string, "null"]`처럼 목록에 `"null"`을 넣는다. `nullable: true`는 3.0 키라 3.1에서는 아무 뜻이 없다(지금은 진단하지 않으니 쓰지 않는다).
- `exclusiveMinimum`/`exclusiveMaximum`은 경계값 숫자다(`exclusiveMinimum: 0`). 3.0의 `exclusiveMinimum: true`(불리언)는 OAV-001.
- JSON Schema 2020-12 키도 쓴다: `const`, `examples`(목록), `prefixItems`, `if`/`then`/`else`, `dependentRequired` 등. 스키마의 `$ref` 옆에 둔 키는 3.1에서 무시되지 않고 함께 적용된다.
- `format`: `int32`, `int64`, `float`, `double`, `date`, `date-time`, `email`, `uuid`, `uri`, `binary`, `byte`, `password` 등.
- 제약: `required`(객체의 필수 속성 이름 목록), `enum`, `default`, `minimum`/`maximum`, `minLength`/`maxLength`, `pattern`, `minItems`/`maxItems`, `uniqueItems`, `readOnly`/`writeOnly`.
- 구성: `properties`, `items`(array에 필수), `additionalProperties`, `allOf`/`oneOf`/`anyOf`, `$ref`.
- `required`에 적은 이름은 그 스키마의 `properties`(자기 것, `allOf` 구성원의 것, `allOf`·`oneOf`·`anyOf` 구성원이면 감싼 스키마의 것)에 있어야 한다. 없으면 그 항목 자리에 OAV-005. property가 하나도 없는 조각 스키마(`oneOf: [{required: [a]}, ...]`의 구성원처럼 감싼 쪽에도 없는 것)는 보지 않는다.
- 요청 본문의 비밀번호 문자열(`format: password`, 또는 이름이 `password`로 끝남: `password`, `newPassword`, `current_password`)에는 `minLength`를 둔다(없으면 OAL-001). 이름이 `email`로 끝나는 요청 본문 문자열(`email`, `newEmail`, `contact_email`)에는 `format: email`을 둔다(없으면 OAL-002). 둘 다 lint라 생성은 막지 않는다. 응답 본문은 보지 않는다.

### 보안

- 스킴은 `components.securitySchemes`에 정의한다(`type: http, scheme: bearer`, `type: apiKey`, `type: oauth2` 등). 정의하지 않은 이름을 `security`에 쓰면 OAV-001.
- 공개 operation은 `security: []`로 전역 보안을 끈다. features `public: true` op와 맞는다.
- manifest에 `backend.auth.api_key`가 있으면 `{type: apiKey, in: header, name: X-API-Key}` 꼴의 스킴(이름은 `Authorization`이 아닌 것)이 API 키다. 이 스킴을 `security`에 적은 operation만 키를 받는다. 블록이 없으면 이 스킴으로 적은 operation도 토큰만 받는다.
  - `security`는 대안 목록이다. `[{bearerAuth: []}, {apiKey: []}]`는 토큰이나 키, `[{apiKey: []}]`는 키만 받는다. 한 항목에 키와 다른 스킴을 함께 적거나 한 operation이 키 헤더를 둘 이상 쓰면 OAMFV-001이다. `in: query`, `name: Authorization`, 헤더 이름으로 쓸 수 없는 이름의 `apiKey` 스킴을 적은 operation도 OAMFV-001이다(키를 읽지 않는다). `in: cookie`는 세션 쿠키의 표기로 보고 묻지 않는다.
  - `{apiKey: ["orders:write"]}`처럼 권한을 적으면 키의 `scopes`에 그 권한이 모두 있어야 한다. 없으면 403이다. 토큰에는 적용하지 않는다.
  - 키를 만들고 없애는 operation에는 키 스킴을 적지 않는다. 전역 `security`에 키를 적었으면 그 operation에서 `security: [{bearerAuth: []}]`로 덮는다.

- 키를 `Authorization: Bearer`로 받으려면 스킴의 `bearerFormat`에 키의 접두어를 적는다: `{type: http, scheme: bearer, bearerFormat: shop_}`. 접두어 꼴(`^[a-z][a-z0-9]*_$`)일 때만 키 스킴이고, `JWT`를 포함한 그 밖의 값과 생략은 토큰이다.
  - 위의 규칙(대안 목록, 권한, OAMFV-001)이 그대로 적용된다. `[{bearerAuth: []}, {shopKey: []}]`는 접두어로 토큰과 키를 가른다. 접두어로 시작하는 값이 틀리면 토큰이나 쿠키로 넘어가지 않고 401이다. `Authorization` 헤더가 둘 이상이면 401이다.
  - 키는 접두어 뒤에 32바이트를 소문자 16진수 64자나 채움 없는 base64url 43자로 적은 것이다.
  - 접두어는 프로젝트에 하나다. manifest에 `backend.auth.api_key`가 있으면 그 `prefix`와 같아야 하고(OAMFV-001) 키는 그 테이블에서 찾는다.
  - 그 블록이 없으면 키를 찾는 일은 사용자 패키지가 한다(manifest GRAMMAR.md "프로젝트가 찾는 키").

### 통문 인증의 operation

manifest의 `backend.auth.type`이 `tongmun`이면 모든 operation이 다음을 지킨다. 어기면 OAMFV-001이다.

```yaml
      operationId: ListOrders
      security: []
      parameters:
        - {name: X-Tongmun-Email, in: header, required: true, schema: {type: string}}
```

- `security: []`를 operation마다 직접 적는다. 전역 `security`가 없거나 비어 있어도 생략하지 않는다.
- `X-Tongmun-Email`은 `in: header`, `required: true`, `type: string`이다. path의 `parameters`에 두거나 `$ref`로 가리켜도 된다. operation에 같은 이름이 있으면 그것을 본다.
- `X-Tongmun-Services`는 선택이다. 선언하면 같은 조건을 지킨다.
- `x-yongol-token-type`은 적지 않는다. 토큰과 역할이 없다.

### 요청을 처리하는 순서

생성 서버는 요청마다 다음 순서로 본다. 앞에서 거절하면 뒤는 하지 않고, 5번 전에는 본문을 읽지 않는다.

1. 헤더 크기(431)와 CSRF(403). 없는 경로와 app의 `domains`가 아닌 호스트는 404다.
2. `rate_limit`(429). 형식이 틀리거나 인증이 없는 요청도 센다.
3. 그 operation의 `security`에 따른 인증(401, 2단계 미완료 403, 저장소 장애 503)과 키의 권한, app의 `roles`(403). `security: []`인 operation은 지나간다.
4. 본문 한도(413). 길이를 밝힌 요청은 읽지 않고 거절한다.
5. 본문 읽기와 메모리 자리(503, manifest GRAMMAR.md "HTTP"). `requestBody`가 없는 operation의 본문은 읽지 않는다.
6. 매개변수와 본문의 스키마 검증, HTML 검사와 정제, 바뀐 본문의 재검증(400), 바인딩, 업무.

그래서 인증도 없고 형식도 틀린 요청의 답은 400이 아니라 401이다. 횟수를 넘긴 요청은 형식이 틀려도 429다. `Expect: 100-continue`를 보낸 클라이언트는 4번까지 통과해야 `100 Continue`를 받는다.

### 화면이 읽는 URL 쿼리

HTTP 요청에서 허용할 이름·타입·길이·필수 여부는 OpenAPI의 `parameters`에 선언한다. 예를 들어 `GET /confirm`에서 `{name: user_code, in: query, schema: {type: string, maxLength: 32}}`를 받는다면 같은 앱의 STML 화면에서 다음처럼 읽는다.

```html
<main data-route="/confirm">
  <section data-component="confirmation" data-in='{code: ctx["query"]["user_code"]}'></section>
</main>
```

여기서 `code`는 컴포넌트의 prop이다. 생성된 React 화면은 `useSearchParams()`에서 `user_code`를 읽어 이 prop으로 전달한다. 화면이나 features에 요청 매개변수 목록을 다시 선언하지 않는다.

- OATGL-001은 해당 업무의 TANGDOWN에서 읽거나 같은 앱의 GET 경로와 일치하는 STML 페이지가 `data-in`에서 실제로 읽은 쿼리만 사용한 것으로 본다. 페이지의 컴포넌트·fetch·action에 쓴 참조를 확인한다. `/post/:id`는 `/post/{id}`와 대응하고 끝 슬래시와 대소문자는 구분한다.
- 매개변수 이름은 철자가 그대로 맞아야 한다. 다른 화면이나 레이아웃, 리터럴, `data-out` 쓰기, 같은 이름의 헤더·본문 등은 쿼리 읽기로 인정하지 않는다. STML 또는 STML과 OpenAPI의 대조에서 검사 오류가 있으면 그 화면의 읽기를 사용하지 않는다.
- 고정 HTML에 따로 작성한 JavaScript는 이 검사에 포함되지 않는다. 서버가 처리할 쿼리는 TANGDOWN 업무에서 실제 입력으로 읽는다. 서버와 화면 어느 쪽에서도 쓰지 않는 선언은 미사용으로 남는다.

### HTML을 받는 본문

생성 서버는 경로와 쿼리, JSON의 키와 문자열 값에서 HTML 태그나 주석, 선언을 만나면 400으로 거절한다. `a < b` 같은 평문 비교식은 그대로 받는다. HTML이 필요한 글 본문만 해당 operation의 `application/json` 요청 스키마에서 다음과 같이 표시한다.

```yaml
requestBody:
  required: true
  content:
    application/json:
      schema:
        type: object
        properties:
          title: {type: string}
          article: {type: string, contentMediaType: text/html}
```

여기서는 `article`에만 HTML을 쓸 수 있다. JSON 키는 대소문자까지 같아야 한다. 다른 operation에서 같은 이름을 쓴다고 허용되지는 않는다. 요청 본문과 최상위 객체, 해당 문자열 속성을 모두 직접 선언한다. `$ref`, 조합 스키마, 중첩 객체, 배열, 추가 속성에는 예외를 적용하지 않는다. JSON 객체에 중복 키나 대소문자만 다른 키가 있으면 400으로 거절한다.

허용한 필드도 바인딩 전에 bluemonday로 정제한다. 문단과 줄바꿈(`p`, `br`), 강조(`strong`, `b`, `em`, `i`), 목록(`ul`, `ol`, `li`), 인용과 코드(`blockquote`, `pre`, `code`), HTTP·HTTPS 링크(`a`의 `href`)만 허용한다. 스크립트, 스타일, 이벤트 속성과 위험한 링크는 제거한다. 정제 결과도 길이와 형식 등 스키마 제약을 만족해야 한다.

GateMan을 거치면 거기서도 서비스·메서드·경로와 해당 JSON 필드를 명시적으로 허용해야 한다. 정제는 생성 서버가 맡는다. 원문 보존이 필요한 문서와 소스 파일은 파일 전송용 `application/octet-stream`으로 보낸다. 응답과 이미 저장된 값은 이 단계에서 바뀌지 않는다. 출력할 때에는 사용하는 문맥에 맞게 이스케이프한다.

## 5. `$ref`

```yaml ok api/openapi.yaml
openapi: 3.1.0
info: {title: Shop, version: "1"}
paths:
  /users/{id}:
    get:
      operationId: GetUser
      parameters:
        - $ref: '#/components/parameters/ID'
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema: {$ref: './common/user.yaml#/User'}
components:
  parameters:
    ID: {name: id, in: path, required: true, schema: {type: integer}}
```

```yaml ok api/common/user.yaml
User:
  type: object
  required: [name]
  properties:
    name: {type: string}
    tag: {$ref: '#/Tag'}
Tag:
  type: string
  maxLength: 20
```

- 같은 파일: `'#/components/schemas/User'`. 조각 파일: `'./common/user.yaml#/User'`(쓴 파일 기준 상대 경로). 조각 파일 안의 `#/...`는 그 조각 파일 기준이다.
- `$ref` 값은 `#`이 들어 있으니 따옴표로 감싼다.
- 대상이 없거나(OAP-003), 파일이 없거나(OAP-003), 원격이거나(OAP-003), 다른 종류의 객체(스키마 자리에 매개변수 등, OAP-003)이면 적재가 멈춘다. 진단은 그 참조를 쓴 `$ref`마다 나온다. 조각 파일 안의 문법·스펙 오류는 그 조각 파일 위치로 나온다.
- 스키마끼리 서로만 가리키는 고리(`A: {$ref: B}`, `B: {$ref: A}`)는 OAV-001.

## 6. 버전

- `openapi: 3.1.0`을 쓴다. 버전은 이 파일의 `openapi` 값이 정한다(manifest에는 버전 키가 없다).
- 값이 정확히 `3.1.0`이 아니면 OAP-005다: `3.0.3` 같은 3.0 문서, `3.1.1`, `3.2.0`, `3.1`, Swagger 2.0(`swagger: "2.0"`, `openapi` 없음), `openapi` 없음. 이때 그 파일은 적재하지 않으므로 다른 진단이 나오지 않는다. 버전을 고친 뒤 다시 검사한다.
- 버전 판별은 kin-openapi 적재보다 먼저다. 다른 버전 문서를 3.1 규칙으로 읽거나, 지원하지 않는 버전의 적재 오류가 진짜 문제를 가리는 일을 막는다.
- 3.0 문서를 옮길 때: `nullable: true` → `type: [x, "null"]`, `minimum: 0` + `exclusiveMinimum: true` → `exclusiveMinimum: 0`, 스키마의 `example` → `examples: [...]`.
- `info.version`도 문자열이다. `version: 1`은 OAP-002, `version: "1"`로 쓴다.

## 7. 확장(`x-*`)

yongol이 읽는 `x-yongol*` 확장은 둘이다.

| 키 | 붙는 곳 | 값 | 뜻 |
|---|---|---|---|
| `x-yongol-token-type` | operation | `access`, `mfa_pending`, `mfa_setup` 가운데 하나(JWT `typ`) | 이 operation이 받는 토큰 종류. 없으면 `access`. `mfa_pending`은 2FA 두 번째 단계(access 토큰은 거절), `mfa_setup`은 인증 앱 등록(access 토큰도 받는다) |
| `x-yongol-observe` | 문서 최상위 | `{method, path, kind, auth}`의 목록(아래 "관측 경로") | operation 없이 서버가 답하는 경로. 관측 계약일 뿐이다 |

```yaml ok
openapi: 3.1.0
info: {title: Shop, version: "1"}
paths:
  /login/mfa:
    post:
      operationId: VerifyMfa
      x-yongol-token-type: mfa_pending
      x-internal-note: second login step
      responses:
        "200": {description: ok}
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer}
security:
  - bearerAuth: []
```

- 그 밖의 `x-yongol*` 키, 또는 `x-yongol-token-type`을 operation 아닌 곳(path item, 스키마, 문서 최상위 등)에, `x-yongol-observe`를 문서 최상위 아닌 곳에 두면 OAV-002.
- 다른 값을 적으면 OAV-009다. 2단계 인증(manifest `backend.auth.mfa`)을 켰는데 `mfa_pending`·`mfa_setup` op의 `security`가 비어 있어도 OAV-009다. 이 절반은 `yongl check`에서만 본다.
- 생성 서버는 2단계 인증이 켜졌을 때만 이 종류를 지키게 한다. 꺼져 있으면 값을 읽지 않고, 모든 op가 access 토큰을 받는다. 종류별 동작은 manifest GRAMMAR.md의 "2단계 인증"에 있다.
- `x-yongol`로 시작하지 않는 `x-*` 키는 작성자 몫이라 yongol은 읽지도 진단하지도 않는다.
- 레거시의 `x-pagination`, `x-sort`, `x-filter`, `x-include`는 없어졌다. 써도 아무 효과가 없다. 페이지·정렬·필터는 평범한 `query` 매개변수(`page`, `sort` + `enum` 등)로 선언한다.
- DB 테이블과 잇는 확장은 두지 않는다. op ↔ 테이블 연결은 features `data`가 맡는다.

### 관측 경로(`x-yongol-observe`)

사용자 코드가 직접 답하는 웹 화면, 로그인, WebSocket 업그레이드처럼 operation이 없는 경로를 적는다. 트래픽을 관측하는 쪽이 계약에 있는 요청인지 가리는 데 읽는다. 용골은 값을 검사만 한다. 핸들러를 생성하지 않고, features·TANGDOWN에 업무를 요구하지 않으며, 인증을 바꾸지 않는다.

```yaml ok
openapi: 3.1.0
info: {title: Shop, version: "1"}
x-yongol-observe:
  - {method: GET, path: /, kind: http, auth: session}
  - {method: POST, path: /login/, kind: http, auth: public}
  - {method: GET, path: /ws, kind: wss, auth: bearer}
paths:
  /orders/{id}:
    get:
      operationId: GetOrder
      parameters:
        - {name: id, in: path, required: true, schema: {type: integer}}
      responses:
        "200": {description: ok}
```

| 키 | 값 |
|---|---|
| `method` | `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `HEAD`, `OPTIONS` 가운데 하나(대문자). `kind: wss`면 `GET`만 |
| `path` | 정적 경로. 글자 그대로 맞추고 끝의 `/`도 구분한다(`/login`과 `/login/`은 다르다) |
| `kind` | `http`, `wss` |
| `auth` | `public`, `session`, `bearer` |

- 네 키를 모두 적고 다른 키는 적지 않는다. 목록이 비었거나 값이 null이어도 안 된다. 쓰지 않으면 키 자체를 뺀다.
- `path`는 `/`로 시작하고 ASCII 영문자, 숫자, `-` `_` `.` `~` `/`만 쓴다. `//`, `.`이나 `..`뿐인 조각, 와일드카드, `{변수}`, `%`는 쓸 수 없다.
- 같은 `method`와 `path`를 두 번 적지 않는다.
- `paths`에 있는 경로는 메서드가 달라도 적지 않는다. `{변수}` 자리에 들어맞는 경로도 같다. 위 문서에서 `/orders/7`은 `/orders/{id}`와 부딪친다. `paths`의 키에 적힌 글자와 맞대며 `servers`의 경로 접두사는 붙이지 않는다.
- 어기면 `x-yongol-observe` 키 자리에 항목마다 OAV-002다. 문구의 `[0]`은 첫 항목이다.

## 8. 자주 틀리는 것

| 틀린 꼴 | 진단 | 바른 꼴 |
|---|---|---|
| `openapi: 3.0.3`, `openapi: 3.1`, `swagger: "2.0"` | OAP-005 | `openapi: 3.1.0` |
| `version: 1` | OAP-002 | `version: "1"` |
| 탭으로 들여쓰기, 같은 키 두 번 | OAP-002 | 공백 들여쓰기, 키 하나 |
| `$ref: 'https://…/user.yaml#/User'` | OAP-003 | 파일을 내려받아 `'./common/user.yaml#/User'` |
| `$ref: '#/components/schemas/Usr'`(오타) | OAP-003 | 정의된 이름 |
| 매개변수에 `schema`와 `content` 둘 다 | OAP-004 | 하나만(보통 `schema`) |
| `"200": {}` | OAV-001 | `"200": {description: ok}` |
| `responses: {}` | OAV-001 | 응답 코드 하나 이상 |
| 경로 `users/{id}` | OAV-001 | `/users/{id}` |
| `{id}` 매개변수에 `required: true` 없음, 또는 이름이 다름 | OAV-001 | `name: id, in: path, required: true` |
| 같은 `operationId` 두 번 | OAV-001 | 파일 안에서 고유하게 |
| `type: int` | OAV-001 | `type: integer` |
| `exclusiveMinimum: true` | OAV-001 | `exclusiveMinimum: 0`(경계값) |
| `type: string` + `nullable: true` | 없음(무시) | `type: [string, "null"]` |
| `security: [{bearerAuth: []}]`인데 스킴 정의 없음 | OAV-001 | `components.securitySchemes.bearerAuth` 정의 |
| `x-yongol-auth: none` | OAV-002 | 공개는 `security: []` |
| path item에 `x-yongol-token-type` | OAV-002 | 그 아래 operation(`post:` 등)에 |
| `x-yongol-observe: []`, 항목에 `methods: GET` | OAV-002 | `{method: GET, path: /, kind: http, auth: session}` |
| `x-yongol-token-type: mfa-pending` | OAV-009 | `x-yongol-token-type: mfa_pending` |
| `/teams/{id}/members/{id}` | OAV-003 | `/teams/{teamID}/members/{memberID}` |
| `GET /users/{id}`와 `GET /users/{userId}/posts` | OAV-004 | 두 경로 모두 `{id}` |
| `required: [name, emial]`인데 `properties`에 `email` | OAV-005 | `required: [name, email]` |
| `"404": {description: not found}` | OAV-006 | `"404": {$ref: '#/components/responses/Error'}` |
| 오류 본문 스키마 `{type: object, properties: {message: {type: string}}}` | OAV-007 | `required: [code, error]`, `code`·`error`는 `{type: string}` |
| 요청 본문 `newPassword: {type: string}` | OAL-001 | `newPassword: {type: string, minLength: 8}` |
| 요청 본문 `email: {type: string}` | OAL-002 | `email: {type: string, format: email}` |
| `x-pagination: {...}` | 없음(무시) | `page`·`limit` 등 `query` 매개변수 |

틀린 예:

```yaml
openapi: 3.0
info:
  title: Shop
  version: 1
paths:
  users/{uid}:
    get:
      x-yongol-auth: none
      parameters:
        - {name: id, in: path, schema: {type: int}}
      responses:
        "200": {}
```

바른 예:

```yaml ok
openapi: 3.1.0
info:
  title: Shop
  version: "1"
paths:
  /users/{id}:
    get:
      operationId: GetUser
      security: []
      parameters:
        - {name: id, in: path, required: true, schema: {type: integer}}
      responses:
        "200": {description: ok}
```

### 테이블 행과 조회 결과

테이블과 같은 이름의 스키마는 행 전체를 나타낸다. 일부 열만 반환하거나 계산값·JOIN 결과를 더하면 `BuildingView`처럼 이름 뒤에 `View`를 붙인다. 같은 이름의 테이블이 있으면 그 테이블이 우선한다. 조회 결과도 원본과 이름이 같은 열의 타입과 제약을 검사한다.
