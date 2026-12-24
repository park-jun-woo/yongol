## tangdown:주제

- 이 문서는 `project` 의 `ManifestCheck` 이다

## tangdown:참조

- `engine` 는 `consumer/pkg/cli` 에서 참조한다

## tangdown:업무

- `ManifestCheck` 를 한다면
  1. {name: "manifest", args: 맥락["request"]["paths"], query: 맥락["query"]} 로 `engine`.`CheckSSOT` 해서 {checks: 맥락["checks"]} 에 쓴다
  2. `check failed` 면 `engine`.`RejectCheck` 한다
