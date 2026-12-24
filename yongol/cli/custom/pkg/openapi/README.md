# openapi

OpenAPI SSOT 파일 하나를 읽고 단독으로 검사한다(kin-openapi v0.153 적재, 원문 위치 진단). 쓰는 법은 `GRAMMAR.md`, 진단 코드는 `codes.yaml`(`codes_gen.go`는 그 생성물).

## 버전별 규칙 세트

yongol이 읽는 OpenAPI 버전은 **파일의 `openapi:` 값**이 정한다. manifest에는 버전 키가 없다. 지금 지원하는 값은 `3.1.0` 하나다.

| 무엇 | 어디 |
|---|---|
| 지원 버전 목록과 버전별 규칙 세트(한 곳) | `rule_sets.go`의 `ruleSets()`: `openapi:` 값 → 규칙 목록 |
| 3.1.0 세트 | `rules310.go`: `spec`(`spec310.go`, kin-openapi `T.Validate`를 3.1·JSON Schema 2020-12 의미로 명시해 OAV-001), `extensions`(`extension_diagnostics.go`, OAV-002), `path-param-repeat`(`repeated_path_params.go`, OAV-003), `path-param-conflict`(`wildcard_conflicts.go`, OAV-004), `required-undeclared`(`undeclared_required.go`, OAV-005), `error-body-missing`(`error_body_missing.go`, OAV-006), `error-body-fields`(`error_body_fields.go`, OAV-007), `password-min-length`(`password_min_length.go`, OAL-001), `email-format`(`email_format.go`, OAL-002) |
| app끼리 | `check_apps.go`: `CheckApps`가 `ParseApps`(`parse_apps.go`, `yongol/<app>/api/openapi.yaml`)로 읽은 app별 문서에서 두 app이 같은 operationId를 쓰면 OAV-008 |
| 규칙 하나 | `rule.go`의 `rule{name, check}`. `check`는 적재된 문서 하나를 검사한다 |
| 버전 판별·세트 선택 | `declared_version.go`(원문 최상위 `openapi` 값과 위치), `select_rules.go`(세트를 고르거나 OAP-005), `supported_versions.go`(진단 문구의 지원 목록 = `ruleSets()`의 키) |
| 흐름 | `parse.go`의 `Parse` |

`Parse`의 순서:

1. kin-openapi보다 먼저 원문(yaml.v3)에서 `openapi` 값을 읽는다. 그 값이 `ruleSets()`의 키가 아니면(3.0.3, 3.1.1, 3.2.0, `3.1`, Swagger 2.0, 값 없음, 빈 파일) OAP-005 하나만 내고 끝난다. 적재하지 않으므로 `Document.T`는 nil이고 다른 진단도 없다.
2. 지원하는 버전이면 kin-openapi로 적재한다. 적재 오류는 OAP-002~004.
3. 그 버전의 규칙 세트를 차례로 돌린다(`run_rules.go`).

원문이 YAML로 읽히지 않으면(예: YAML에 없는 `\/` 이스케이프가 든 JSON) 1에서 판별하지 못한다. 그때는 적재한 뒤 모델의 `openapi` 값(`T.OpenAPI`)으로 같은 `selectRules`를 거친다. 적재도 실패하면 그 문법 오류(OAP-002)가 나온다.

### 판별이 kin-openapi보다 먼저인 까닭

- kin-openapi는 3.0·3.1·3.2를 모두 받고, 적재 중에도 문서의 버전에 따라 다르게 읽는다(스키마 `$ref` 옆 키를 3.1부터 적용, Reference의 `summary`·`description` 덮어쓰기, `exclusiveMinimum` 불리언/숫자 등). 지원하지 않는 버전을 일단 적재하면 그 버전의 의미로 읽은 모델이 생기고, 적재 오류(OAP-002~004)가 정작 고쳐야 할 버전 문제를 가린다. 먼저 판별하면 사용자는 버전 진단 하나만 본다.
- 규칙은 세트가 의미를 정한다. `spec310`은 `openapi3.IsOpenAPI31OrLater()`를 직접 넘긴다. kin-openapi가 문서의 값에서 짐작하는 것에 기대지 않으므로, 3.1.0 세트는 늘 3.1 의미(`type: [string, "null"]`, 숫자 `exclusiveMinimum`, `const`·`examples` 등 JSON Schema 2020-12)로 검사한다.

### 새 버전을 더하는 절차

기존 세트는 고치지 않는다. 새 버전의 의미가 다른 규칙만 새로 쓴다.

1. 바뀐 규칙만 새 파일로 쓴다(예: `spec320.go`가 `IsOpenAPI32OrLater()`로 검증).
2. 그 버전의 세트 함수를 만든다(예: `rules320.go`). 앞 버전 세트를 받아 이름(`rule.name`)이 같은 규칙만 바꾸고 새 규칙을 더한다. 바뀌지 않은 규칙(예: `extensions`)은 앞 세트 것을 그대로 쓴다.
3. `ruleSets()`에 키 하나를 더한다(`"3.2.0": rules320()`). 지원 목록, OAP-005 문구, 판별은 이 표를 따라 저절로 바뀐다.
4. `codes.yaml`의 OAP-005 summary·explain(지원 버전), `GRAMMAR.md` 6절, 시험(`rule_sets_test.go`, `supported_versions_test.go`, `select_rules_test.go`)을 고친다.

한 버전을 지원에서 뺄 때는 `ruleSets()`에서 그 키를 지운다. 그 버전 파일은 OAP-005가 된다.

### 교차 검사·생성기 (설계만, 구현 없음)

교차 검사와 생성기는 아직 없다. 만들 때 같은 버전 키를 따른다.

- 버전 키는 `Document`의 `T.OpenAPI`(적재된 문서는 늘 `ruleSets()`의 키 하나)다. 교차 규칙·생성기도 버전 → 구현 표를 두고, 키 집합은 `ruleSets()`와 같아야 한다(시험이 대조). 단독 세트에 없는 버전은 OAP-005에서 멈추므로 교차 검사·생성기에 오지 않는다.
- 새 버전을 더할 때 단독 세트와 함께 교차·생성 표에도 키를 더한다. 표에 키가 빠지면 시험이 실패해, 새 버전이 낡은 규칙으로 조용히 처리되는 일을 막는다.
