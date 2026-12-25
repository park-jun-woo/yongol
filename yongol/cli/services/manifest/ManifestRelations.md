# Manifest 면제와 우선순위

각 면제 사안은 명세의 값에서 면제 사유를 판정한다. 규칙 표를 구성할 때
면제 사유와 규칙, 우선하는 규칙과 가려지는 규칙 사이의 간선을 각각 판정한다.
간선의 방향은 원인에서 대상으로 향한다. 연쇄 억제와 추적은 같은 간선을 사용한다.

## tangdown:주제

- 이 문서는 `manifest` 의 `ManifestRelations` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OpenAPI 계약 없음` 은 {value: "openapi", list: 맥락["controllers"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `통문 인증` 은 {value: 맥락["authType"], target: "tongmun"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `cookie 전송 없음` 은 {value: "cookie", list: 맥락["modes"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `hybrid 전송 있음` 은 {value: "hybrid", list: 맥락["modes"]} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다
- `전송 방식 존재` 는 {value: 맥락["modes"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `신뢰 프록시 선언` 은 {value: 맥락["trustedProxies"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `이중 인증 사용 미지정 또는 해제` 은 {value: 맥락["mfa"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `CORS 비활성` 은 {value: 맥락["cors"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `추적 비활성` 은 {value: 맥락["tracing"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `프런트엔드 비활성` 은 {value: 맥락["frontend"], target: "false"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `면제 사유와 적용 규칙` 은 {value: 맥락["edge"], list: "X-OPENCLI>MFV-006,X-FRONT-OFF>MFV-019,X-FRONT-OFF>MFV-020,X-NO-COOKIE>MFV-022,X-OPENCLI>MFV-023,X-OPENCLI>MFV-024,X-MFA-OFF>MFV-028,X-MFA-OFF>MFV-029,X-MFA-OFF>MFV-030,X-MFA-OFF>MFV-031,X-MFA-OFF>MFV-032,X-CORS-OFF>MFV-036,X-TRACE-OFF>MFV-041,X-TRACE-OFF>MFV-042,X-FRONT-OFF>MFV-052,X-NO-COOKIE>MFL-004,X-COOKIE>MFL-007,X-PROXY>MFL-008,X-MFA-OFF>MFL-009,X-MFA-OFF>MFL-010,X-TONGMUN>MFV-011,X-TONGMUN>MFV-012,X-TONGMUN>MFV-023,X-TONGMUN>MFV-024"} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다
- `우선 규칙과 가려지는 규칙` 은 {value: 맥락["edge"], list: "MFV-006>MFV-023,MFV-010>MFV-022,MFV-010>MFL-007,MFV-010>MFL-004,MFV-023>MFV-024,MFV-046>MFV-022,MFV-046>MFL-007,MFV-046>MFL-004"} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다
- `이중 인증을 명시적으로 끔` 은 {value: 맥락["mfa"], target: "false"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `이중 인증 선언` 은 {value: 맥락["mfaDeclared"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `실효 컨트롤러 지정` 은 {value: 맥락["controllers"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `OpenCLI 계약 없음` 은 {value: "opencli", list: 맥락["controllers"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `우선순위 간선의 시작 규칙` 은 {value: 맥락["source"], list: "MFV-006,MFV-010,MFV-023,MFV-046"} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다

## tangdown:사안

- `X-OPENCLI` 의 경우에
  1. `OpenAPI 계약 없음` 은 일반 규칙이다

- `X-NO-COOKIE` 의 경우에
  1. `cookie 전송 없음` 은 일반 규칙이다
  2. `hybrid 전송 있음` 은 예외 규칙이다
  3. `hybrid 전송 있음` 이면 `cookie 전송 없음` 무효다

- `X-COOKIE` 의 경우에
  1. `전송 방식 존재` 는 일반 규칙이다
  2. `쿠키를 쓰지 않는 전송 구성` 은 `X-NO-COOKIE` 판정 쓰는 예외 규칙이다
  3. `쿠키를 쓰지 않는 전송 구성` 이면 `전송 방식 존재` 무효다

- `X-PROXY` 의 경우에
  1. `신뢰 프록시 선언` 은 일반 규칙이다

- `X-MFA-OFF` 의 경우에
  1. `이중 인증 사용 미지정 또는 해제` 은 일반 규칙이다
  2. `이중 인증 선언` 은 예외 규칙이다
  3. `이중 인증을 명시적으로 끔` 은 예외 규칙이다
  4. `이중 인증 선언` 이면 `이중 인증 사용 미지정 또는 해제` 무효다
  5. `이중 인증을 명시적으로 끔` 이면 `이중 인증 선언` 무효다

- `X-CORS-OFF` 의 경우에
  1. `CORS 비활성` 은 일반 규칙이다

- `X-TRACE-OFF` 의 경우에
  1. `추적 비활성` 은 일반 규칙이다

- `X-FRONT-OFF` 의 경우에
  1. `실효 컨트롤러 지정` 은 일반 규칙이다
  2. `OpenCLI 계약 없음` 은 예외 규칙이다
  3. `OpenAPI 계약 없음` 은 예외 규칙이다
  4. `프런트엔드 비활성` 은 예외 규칙이다
  5. `OpenCLI 계약 없음` 이면 `실효 컨트롤러 지정` 무효다
  6. `OpenAPI 계약 없음` 이면 `OpenCLI 계약 없음` 무효다
  7. `프런트엔드 비활성` 이면 `OpenCLI 계약 없음` 무효다

- `X-TONGMUN` 의 경우에
  1. `통문 인증` 은 일반 규칙이다

- `ManifestExemption` 의 경우에
  1. `면제 사유와 적용 규칙` 은 일반 규칙이다

- `ManifestPrioritySource` 의 경우에
  1. `우선순위 간선의 시작 규칙` 은 일반 규칙이다

- `ManifestPriority` 의 경우에
  1. `우선 규칙과 가려지는 규칙` 은 일반 규칙이다
