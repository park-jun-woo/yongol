## tangdown:주제

- 이 문서는 `check` 의 `ProjectChecks` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다
- `ground` 는 `consumer/pkg/ground` 에서 참조한다

## tangdown:규칙

- `writes absent` 는 {value: 맥락["writes"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `reads present` 는 {value: 맥락["reads"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `invalidations above 0` 은 {value: 맥락["invalidations"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `deprecated present` 는 {value: 맥락["deprecated"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `required present` 는 {value: 맥락["required"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `parameter present` 는 {value: 맥락["parameter"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `guarded present` 는 {value: 맥락["guarded"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `empty target` 는 {value: 맥락["target"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다
- `relations above 0` 은 {value: 맥락["relations"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `lockFound present` 는 {value: 맥락["lockFound"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `valid absent` 는 {value: 맥락["valid"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `validLock present` 는 {value: 맥락["validLock"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `generable present` 는 {value: 맥락["generable"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `manifest present` 는 {value: 맥락["manifest"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `blockedMF present` 는 {value: 맥락["blockedMF"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `features present` 는 {value: 맥락["features"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `blockedFT present` 는 {value: 맥락["blockedFT"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `serviceDocuments present` 는 {value: 맥락["serviceDocuments"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `blockedTG present` 는 {value: 맥락["blockedTG"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `blockedYG present` 는 {value: 맥락["blockedYG"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `style present` 는 {value: 맥락["style"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `blockedCS present` 는 {value: 맥락["blockedCS"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `site present` 는 {value: 맥락["site"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `blockedST present` 는 {value: 맥락["blockedST"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `site absent` 는 {value: 맥락["site"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `api absent` 는 {value: 맥락["api"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `blockedOA present` 는 {value: 맥락["blockedOA"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `hurls above 0` 은 {value: 맥락["hurls"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `blockedHU present` 는 {value: 맥락["blockedHU"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `tables absent` 는 {value: 맥락["tables"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `blockedPG present` 는 {value: 맥락["blockedPG"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `manifest absent` 는 {value: 맥락["manifest"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `serviceCount above 0` 은 {value: 맥락["serviceCount"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `api present` 는 {value: 맥락["api"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `queries absent` 는 {value: 맥락["queries"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `blockedMO present` 는 {value: 맥락["blockedMO"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `auth absent` 는 {value: 맥락["auth"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `features absent` 는 {value: 맥락["features"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `blockedTS present` 는 {value: 맥락["blockedTS"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `apiCount above 1` 은 {value: 맥락["apiCount"], target: 1} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `apiKeys present` 는 {value: 맥락["apiKeys"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `tables present` 는 {value: 맥락["tables"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `graph evaluation` 는 {value: true} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `no exceptions` 는 {value: 맥락["exceptions"], target: 0} 을 기준으로 하는 `expression`.`IsNotGreaterThan` 쓰는 규칙이다
- `supersedes above 0` 은 {value: 맥락["supersedes"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `lintRule present` 는 {value: 맥락["lintRule"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `shadowed present` 는 {value: 맥락["shadowed"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `verdict above 0` 은 {value: 맥락["verdict"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `activated absent` 는 {value: 맥락["activated"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `excluded present` 는 {value: 맥락["excluded"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `activated present` 는 {value: 맥락["activated"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `ordered present` 는 {value: 맥락["ordered"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

- `cli present` 는 {value: 맥락["cli"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `cli absent` 는 {value: 맥락["cli"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `contracts mixed` 는 {value: 맥락["mixed"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `blockedOC present` 는 {value: 맥락["blockedOC"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `services absent` 는 {value: 맥락["serviceDocuments"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `cliCount above 1` 은 {value: 맥락["cliCount"], target: 1} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `cliCount above 0` 은 {value: 맥락["cliCount"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `no server contract` 는 {value: 맥락["serverCount"], target: 0} 을 기준으로 하는 `expression`.`IsNotGreaterThan` 쓰는 규칙이다
- `async present` 는 {value: 맥락["async"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `async absent` 는 {value: 맥락["async"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `blockedAA present` 는 {value: 맥락["blockedAA"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `asyncCount above 1` 은 {value: 맥락["asyncCount"], target: 1} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `not one endpoint` 는 {value: 맥락["matches"], target: 1} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `command path differs` 는 {value: 맥락["commandPath"], target: 맥락["featurePath"]} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다

## tangdown:사안

- `cli-available` 의 경우에
  1. `cli present` 는 일반 규칙이다
  2. `blockedOC present` 는 예외 규칙이다
  3. `blockedOC present` 면 `cli present` 무효다

- `inspect-cli-services` 의 경우에
  1. `cli ready` 는 `cli-available` 판정 쓰는 일반 규칙이다
  2. `services absent` 는 예외 규칙이다
  3. `blockedTG present` 는 예외 규칙이다
  4. `blockedYG present` 는 예외 규칙이다
  5. `services absent` 면 `cli ready` 무효다
  6. `blockedTG present` 면 `cli ready` 무효다
  7. `blockedYG present` 면 `cli ready` 무효다

- `inspect-cli-features` 의 경우에
  1. `features present` 는 일반 규칙이다
  2. `cli absent` 는 예외 규칙이다
  3. `contracts mixed` 는 예외 규칙이다
  4. `blockedOC present` 는 예외 규칙이다
  5. `blockedFT present` 는 예외 규칙이다
  6. `cli absent` 면 `features present` 무효다
  7. `contracts mixed` 면 `cli absent` 무효다
  8. `blockedOC present` 면 `features present` 무효다
  9. `blockedFT present` 면 `features present` 무효다

- `inspect-cli-binaries` 의 경우에
  1. `cliCount above 1` 은 일반 규칙이다

- `inspect-cli-server` 의 경우에
  1. `cliCount above 0` 은 일반 규칙이다
  2. `no server contract` 는 예외 규칙이다
  3. `services absent` 는 예외 규칙이다
  4. `blockedOC present` 는 예외 규칙이다
  5. `blockedTG present` 는 예외 규칙이다
  6. `blockedYG present` 는 예외 규칙이다
  7. `no server contract` 면 `cliCount above 0` 무효다
  8. `services absent` 면 `cliCount above 0` 무효다
  9. `blockedOC present` 면 `cliCount above 0` 무효다
  10. `blockedTG present` 면 `cliCount above 0` 무효다
  11. `blockedYG present` 면 `cliCount above 0` 무효다

- `async-available` 의 경우에
  1. `async present` 는 일반 규칙이다
  2. `blockedAA present` 는 예외 규칙이다
  3. `blockedAA present` 면 `async present` 무효다

- `inspect-async-services` 의 경우에
  1. `async ready` 는 `async-available` 판정 쓰는 일반 규칙이다
  2. `services absent` 는 예외 규칙이다
  3. `blockedTG present` 는 예외 규칙이다
  4. `blockedYG present` 는 예외 규칙이다
  5. `services absent` 면 `async ready` 무효다
  6. `blockedTG present` 면 `async ready` 무효다
  7. `blockedYG present` 면 `async ready` 무효다

- `inspect-async-features` 의 경우에
  1. `features present` 는 일반 규칙이다
  2. `async absent` 는 예외 규칙이다
  3. `contracts mixed` 는 예외 규칙이다
  4. `blockedAA present` 는 예외 규칙이다
  5. `blockedFT present` 는 예외 규칙이다
  6. `async absent` 면 `features present` 무효다
  7. `contracts mixed` 면 `async absent` 무효다
  8. `blockedAA present` 면 `features present` 무효다
  9. `blockedFT present` 면 `features present` 무효다

- `inspect-async-auth` 의 경우에
  1. `async ready` 는 `async-available` 판정 쓰는 일반 규칙이다
  2. `auth absent` 는 예외 규칙이다
  3. `blockedMF present` 는 예외 규칙이다
  4. `auth absent` 면 `async ready` 무효다
  5. `blockedMF present` 면 `async ready` 무효다

- `inspect-async-routes` 의 경우에
  1. `asyncCount above 1` 은 일반 규칙이다
  2. `blockedAA present` 는 예외 규칙이다
  3. `blockedMF present` 는 예외 규칙이다
  4. `blockedAA present` 면 `asyncCount above 1` 무효다
  5. `blockedMF present` 면 `asyncCount above 1` 무효다

- `unbound-command` 의 경우에
  1. `not one endpoint` 는 일반 규칙이다

- `mismatched-command` 의 경우에
  1. `command path differs` 는 일반 규칙이다


- `success-unhandled` 의 경우에
  1. `writes absent` 는 일반 규칙이다
  2. `reads present` 는 예외 규칙이다
  3. `invalidations above 0` 은 예외 규칙이다
  4. `reads present` 면 `writes absent` 무효다
  5. `invalidations above 0` 이면 `writes absent` 무효다

- `retired-input` 의 경우에
  1. `deprecated present` 는 일반 규칙이다
  2. `required present` 는 예외 규칙이다
  3. `parameter present` 는 예외 규칙이다
  4. `required present` 면 `deprecated present` 무효다
  5. `parameter present` 면 `deprecated present` 무효다

- `guarded-transition` 의 경우에
  1. `guarded present` 는 일반 규칙이다
  2. `empty target` 는 예외 규칙이다
  3. `relations above 0` 은 예외 규칙이다
  4. `empty target` 면 `guarded present` 무효다
  5. `relations above 0` 이면 `guarded present` 무효다

- `verify-lock` 의 경우에
  1. `lockFound present` 는 일반 규칙이다
  2. `valid absent` 는 예외 규칙이다
  3. `valid absent` 면 `lockFound present` 무효다

- `lock-ready` 의 경우에
  1. `validLock present` 는 일반 규칙이다

- `source-valid` 의 경우에
  1. `generable present` 는 일반 규칙이다

- `manifest-available` 의 경우에
  1. `manifest present` 는 일반 규칙이다
  2. `blockedMF present` 는 예외 규칙이다
  3. `blockedMF present` 면 `manifest present` 무효다

- `inspect-features` 의 경우에
  1. `features present` 는 일반 규칙이다
  2. `blockedFT present` 는 예외 규칙이다
  3. `blockedFT present` 면 `features present` 무효다

- `inspect-services` 의 경우에
  1. `serviceDocuments present` 는 일반 규칙이다
  2. `blockedTG present` 는 예외 규칙이다
  3. `blockedYG present` 는 예외 규칙이다
  4. `blockedTG present` 면 `serviceDocuments present` 무효다
  5. `blockedYG present` 면 `serviceDocuments present` 무효다

- `inspect-style` 의 경우에
  1. `style present` 는 일반 규칙이다
  2. `blockedCS present` 는 예외 규칙이다
  3. `blockedCS present` 면 `style present` 무효다

- `inspect-frontend` 의 경우에
  1. `site present` 는 일반 규칙이다
  2. `blockedST present` 는 예외 규칙이다
  3. `blockedST present` 면 `site present` 무효다

- `inspect-style-site` 의 경우에
  1. `style present` 는 일반 규칙이다
  2. `site absent` 는 예외 규칙이다
  3. `blockedCS present` 는 예외 규칙이다
  4. `blockedST present` 는 예외 규칙이다
  5. `site absent` 면 `style present` 무효다
  6. `blockedCS present` 면 `style present` 무효다
  7. `blockedST present` 면 `style present` 무효다

- `inspect-site-api` 의 경우에
  1. `site present` 는 일반 규칙이다
  2. `api absent` 는 예외 규칙이다
  3. `blockedST present` 는 예외 규칙이다
  4. `blockedOA present` 는 예외 규칙이다
  5. `api absent` 면 `site present` 무효다
  6. `blockedST present` 면 `site present` 무효다
  7. `blockedOA present` 면 `site present` 무효다

- `inspect-hurl-api` 의 경우에
  1. `hurls above 0` 은 일반 규칙이다
  2. `api absent` 는 예외 규칙이다
  3. `blockedHU present` 는 예외 규칙이다
  4. `blockedOA present` 는 예외 규칙이다
  5. `api absent` 면 `hurls above 0` 무효다
  6. `blockedHU present` 면 `hurls above 0` 무효다
  7. `blockedOA present` 면 `hurls above 0` 무효다

- `inspect-features-api` 의 경우에
  1. `features present` 는 일반 규칙이다
  2. `api absent` 는 예외 규칙이다
  3. `contracts mixed` 는 예외 규칙이다
  4. `blockedFT present` 는 예외 규칙이다
  5. `blockedOA present` 는 예외 규칙이다
  6. `api absent` 면 `features present` 무효다
  7. `contracts mixed` 면 `api absent` 무효다
  8. `blockedFT present` 면 `features present` 무효다
  9. `blockedOA present` 면 `features present` 무효다

- `inspect-features-schema` 의 경우에
  1. `features present` 는 일반 규칙이다
  2. `tables absent` 는 예외 규칙이다
  3. `blockedFT present` 는 예외 규칙이다
  4. `blockedPG present` 는 예외 규칙이다
  5. `tables absent` 면 `features present` 무효다
  6. `blockedFT present` 면 `features present` 무효다
  7. `blockedPG present` 면 `features present` 무효다

- `inspect-site-auth` 의 경우에
  1. `site present` 는 일반 규칙이다
  2. `api absent` 는 예외 규칙이다
  3. `manifest absent` 는 예외 규칙이다
  4. `blockedST present` 는 예외 규칙이다
  5. `blockedOA present` 는 예외 규칙이다
  6. `blockedMF present` 는 예외 규칙이다
  7. `api absent` 면 `site present` 무효다
  8. `manifest absent` 면 `site present` 무효다
  9. `blockedST present` 면 `site present` 무효다
  10. `blockedOA present` 면 `site present` 무효다
  11. `blockedMF present` 면 `site present` 무효다

- `inspect-api-services` 의 경우에
  1. `serviceCount above 0` 은 일반 규칙이다
  2. `api absent` 는 예외 규칙이다
  3. `blockedOA present` 는 예외 규칙이다
  4. `blockedTG present` 는 예외 규칙이다
  5. `blockedYG present` 는 예외 규칙이다
  6. `api absent` 면 `serviceCount above 0` 무효다
  7. `blockedOA present` 면 `serviceCount above 0` 무효다
  8. `blockedTG present` 면 `serviceCount above 0` 무효다
  9. `blockedYG present` 면 `serviceCount above 0` 무효다

- `inspect-api-auth` 의 경우에
  1. `api present` 는 일반 규칙이다
  2. `auth absent` 는 예외 규칙이다
  3. `blockedOA present` 는 예외 규칙이다
  4. `blockedMF present` 는 예외 규칙이다
  5. `auth absent` 면 `api present` 무효다
  6. `blockedOA present` 면 `api present` 무효다
  7. `blockedMF present` 면 `api present` 무효다

- `inspect-api-schema` 의 경우에
  1. `api present` 는 일반 규칙이다
  2. `tables absent` 는 예외 규칙이다
  3. `blockedOA present` 는 예외 규칙이다
  4. `blockedPG present` 는 예외 규칙이다
  5. `tables absent` 면 `api present` 무효다
  6. `blockedOA present` 면 `api present` 무효다
  7. `blockedPG present` 면 `api present` 무효다

- `inspect-services-models` 의 경우에
  1. `serviceCount above 0` 은 일반 규칙이다
  2. `queries absent` 는 예외 규칙이다
  3. `blockedTG present` 는 예외 규칙이다
  4. `blockedYG present` 는 예외 규칙이다
  5. `blockedMO present` 는 예외 규칙이다
  6. `queries absent` 면 `serviceCount above 0` 무효다
  7. `blockedTG present` 면 `serviceCount above 0` 무효다
  8. `blockedYG present` 면 `serviceCount above 0` 무효다
  9. `blockedMO present` 면 `serviceCount above 0` 무효다

- `inspect-services-schema` 의 경우에
  1. `serviceCount above 0` 은 일반 규칙이다
  2. `tables absent` 는 예외 규칙이다
  3. `blockedTG present` 는 예외 규칙이다
  4. `blockedYG present` 는 예외 규칙이다
  5. `blockedPG present` 는 예외 규칙이다
  6. `tables absent` 면 `serviceCount above 0` 무효다
  7. `blockedTG present` 면 `serviceCount above 0` 무효다
  8. `blockedYG present` 면 `serviceCount above 0` 무효다
  9. `blockedPG present` 면 `serviceCount above 0` 무효다

- `inspect-services-auth` 의 경우에
  1. `serviceCount above 0` 은 일반 규칙이다
  2. `auth absent` 는 예외 규칙이다
  3. `blockedTG present` 는 예외 규칙이다
  4. `blockedYG present` 는 예외 규칙이다
  5. `blockedMF present` 는 예외 규칙이다
  6. `auth absent` 면 `serviceCount above 0` 무효다
  7. `blockedTG present` 면 `serviceCount above 0` 무효다
  8. `blockedYG present` 면 `serviceCount above 0` 무효다
  9. `blockedMF present` 면 `serviceCount above 0` 무효다

- `inspect-service-operations` 의 경우에
  1. `serviceDocuments present` 는 일반 규칙이다
  2. `features absent` 는 예외 규칙이다
  3. `blockedTG present` 는 예외 규칙이다
  4. `blockedYG present` 는 예외 규칙이다
  5. `blockedFT present` 는 예외 규칙이다
  6. `features absent` 면 `serviceDocuments present` 무효다
  7. `blockedTG present` 면 `serviceDocuments present` 무효다
  8. `blockedYG present` 면 `serviceDocuments present` 무효다
  9. `blockedFT present` 면 `serviceDocuments present` 무효다

- `inspect-service-hosts` 의 경우에
  1. `serviceDocuments present` 는 일반 규칙이다
  2. `blockedTG present` 는 예외 규칙이다
  3. `blockedYG present` 는 예외 규칙이다
  4. `blockedTS present` 는 예외 규칙이다
  5. `blockedTG present` 면 `serviceDocuments present` 무효다
  6. `blockedYG present` 면 `serviceDocuments present` 무효다
  7. `blockedTS present` 면 `serviceDocuments present` 무효다

- `inspect-across-apps` 의 경우에
  1. `apiCount above 1` 은 일반 규칙이다
  2. `blockedOA present` 는 예외 규칙이다
  3. `blockedOA present` 면 `apiCount above 1` 무효다

- `inspect-models-schema` 의 경우에
  1. `tables present` 는 일반 규칙이다
  2. `queries absent` 는 예외 규칙이다
  3. `blockedMO present` 는 예외 규칙이다
  4. `blockedPG present` 는 예외 규칙이다
  5. `queries absent` 면 `tables present` 무효다
  6. `blockedMO present` 면 `tables present` 무효다
  7. `blockedPG present` 면 `tables present` 무효다

- `inspect-schema-auth` 의 경우에
  1. `manifest present` 는 일반 규칙이다
  2. `tables absent` 는 예외 규칙이다
  3. `apiKeys present` 는 예외 규칙이다
  4. `blockedMF present` 는 예외 규칙이다
  5. `blockedPG present` 는 예외 규칙이다
  6. `tables absent` 면 `manifest present` 무효다
  7. `apiKeys present` 면 `tables absent` 무효다
  8. `blockedMF present` 면 `manifest present` 무효다
  9. `blockedPG present` 면 `manifest present` 무효다

- `inspect-feature-auth` 의 경우에
  1. `features present` 는 일반 규칙이다
  2. `manifest absent` 는 예외 규칙이다
  3. `blockedFT present` 는 예외 규칙이다
  4. `blockedMF present` 는 예외 규칙이다
  5. `manifest absent` 면 `features present` 무효다
  6. `blockedFT present` 면 `features present` 무효다
  7. `blockedMF present` 면 `features present` 무효다

- `graph-required` 의 경우에
  1. `graph evaluation` 는 일반 규칙이다
  2. `no exceptions` 는 예외 규칙이다
  3. `supersedes above 0` 은 예외 규칙이다
  4. `lintRule present` 는 예외 규칙이다
  5. `shadowed present` 는 예외 규칙이다
  6. `no exceptions` 면 `graph evaluation` 무효다
  7. `supersedes above 0` 이면 `no exceptions` 무효다
  8. `lintRule present` 면 `no exceptions` 무효다
  9. `shadowed present` 면 `no exceptions` 무효다

- `counter-prevails` 의 경우에
  1. `verdict above 0` 은 일반 규칙이다
  2. `activated absent` 는 예외 규칙이다
  3. `excluded present` 는 예외 규칙이다
  4. `activated absent` 면 `verdict above 0` 무효다
  5. `excluded present` 면 `verdict above 0` 무효다

- `counter-suppressed` 의 경우에
  1. `activated present` 는 일반 규칙이다
  2. `winning counter` 는 `counter-prevails` 판정 쓰는 예외 규칙이다
  3. `winning counter` 면 `activated present` 무효다

- `sort-findings` 의 경우에
  1. `ordered present` 는 일반 규칙이다

- `apply-waiver` 의 경우에
  1. `lintRule present` 는 일반 규칙이다

## tangdown:업무

- `inspect project` 를 한다면
  1. `manifest` 는 필수다
  2. `blockedMF` 는 필수다
  3. `actions` 는 필수다
  4. `apps` 는 필수다
  5. `manifest-available` 면 {action: 맥락["actions"]["validateManifest"]} 로 `ground`.`Apply` 한다
  6. {action: 맥락["actions"]["snapshot"]} 로 `ground`.`Apply` 한다
  7. 맥락["apps"] 의 각 `app` 에 대하여
    1. {action: 맥락["app"]} 로 `ground`.`Apply` 한다
  8. {action: 맥락["actions"]["crossChecks"]} 로 `ground`.`Apply` 한다

- `inspect manifest` 를 한다면
  1. `actions` 는 필수다
  2. {action: 맥락["actions"]["measure"]} 로 `ground`.`Apply` 한다
  3. {action: 맥락["actions"]["simple"]} 로 `ground`.`Apply` 한다
  4. {action: 맥락["actions"]["judge"]} 로 `ground`.`Apply` 한다
  5. {action: 맥락["actions"]["sort"]} 로 `ground`.`Apply` 한다

- `inspect lock` 를 한다면
  1. `lockFound` 는 필수다
  2. `valid` 는 필수다
  3. `actions` 는 필수다
  4. `validLock` 는 필수다
  5. `verify-lock` 면 {action: 맥락["actions"]["parseLock"]} 로 `ground`.`Apply` 한다
  6. `lock-ready` 면 {action: 맥락["actions"]["compareLock"]} 로 `ground`.`Apply` 한다

- `inspect app` 를 한다면
  1. `features` 는 필수다
  2. `blockedFT` 는 필수다
  3. `actions` 는 필수다
  4. `serviceDocuments` 는 필수다
  5. `blockedTG` 는 필수다
  6. `blockedYG` 는 필수다
  7. `style` 는 필수다
  8. `blockedCS` 는 필수다
  9. `site` 는 필수다
  10. `blockedST` 는 필수다
  11. `inspect-features` 면 {action: 맥락["actions"]["features"]} 로 `ground`.`Apply` 한다
  12. `inspect-services` 면 {action: 맥락["actions"]["services"]} 로 `ground`.`Apply` 한다
  13. `inspect-style` 면 {action: 맥락["actions"]["style"]} 로 `ground`.`Apply` 한다
  14. `inspect-style` 면 {action: 맥락["actions"]["buildStyle"]} 로 `ground`.`Apply` 한다
  15. `inspect-frontend` 면 {action: 맥락["actions"]["frontend"]} 로 `ground`.`Apply` 한다

- `inspect pairs` 를 한다면
  1. `style` 는 필수다
  2. `site` 는 필수다
  3. `blockedCS` 는 필수다
  4. `blockedST` 는 필수다
  5. `actions` 는 필수다
  6. `api` 는 필수다
  7. `blockedOA` 는 필수다
  8. `hurls` 는 필수다
  9. `blockedHU` 는 필수다
  10. `features` 는 필수다
  11. `mixed` 는 필수다
  12. `blockedFT` 는 필수다
  13. `tables` 는 필수다
  14. `blockedPG` 는 필수다
  15. `manifest` 는 필수다
  16. `blockedMF` 는 필수다
  17. `serviceCount` 는 필수다
  18. `blockedTG` 는 필수다
  19. `blockedYG` 는 필수다
  20. `queries` 는 필수다
  21. `blockedMO` 는 필수다
  22. `auth` 는 필수다
  23. `serviceDocuments` 는 필수다
  24. `blockedTS` 는 필수다
  25. `cli` 는 필수다
  26. `blockedOC` 는 필수다
  27. `async` 는 필수다
  28. `blockedAA` 는 필수다
  29. `inspect-style-site` 면 {action: 맥락["actions"]["style-site"]} 로 `ground`.`Apply` 한다
  30. `inspect-site-api` 면 {action: 맥락["actions"]["site-api"]} 로 `ground`.`Apply` 한다
  31. `inspect-hurl-api` 면 {action: 맥락["actions"]["hurl-api"]} 로 `ground`.`Apply` 한다
  32. `inspect-features-api` 면 {action: 맥락["actions"]["features-api"]} 로 `ground`.`Apply` 한다
  33. `inspect-features-schema` 면 {action: 맥락["actions"]["features-schema"]} 로 `ground`.`Apply` 한다
  34. `inspect-site-auth` 면 {action: 맥락["actions"]["site-auth"]} 로 `ground`.`Apply` 한다
  35. `inspect-api-services` 면 {action: 맥락["actions"]["api-services"]} 로 `ground`.`Apply` 한다
  36. `inspect-api-schema` 면 {action: 맥락["actions"]["api-schema"]} 로 `ground`.`Apply` 한다
  37. `inspect-services-models` 면 {action: 맥락["actions"]["services-models"]} 로 `ground`.`Apply` 한다
  38. `inspect-services-schema` 면 {action: 맥락["actions"]["services-schema"]} 로 `ground`.`Apply` 한다
  39. `inspect-services-auth` 면 {action: 맥락["actions"]["services-auth"]} 로 `ground`.`Apply` 한다
  40. `inspect-service-operations` 면 {action: 맥락["actions"]["service-operations"]} 로 `ground`.`Apply` 한다
  41. `inspect-service-hosts` 면 {action: 맥락["actions"]["service-hosts"]} 로 `ground`.`Apply` 한다

  42. `inspect-cli-services` 면 {action: 맥락["actions"]["cli-services"]} 로 `ground`.`Apply` 한다
  43. `inspect-cli-features` 면 {action: 맥락["actions"]["cli-features"]} 로 `ground`.`Apply` 한다
  44. `inspect-async-services` 면 {action: 맥락["actions"]["async-services"]} 로 `ground`.`Apply` 한다
  45. `inspect-async-features` 면 {action: 맥락["actions"]["async-features"]} 로 `ground`.`Apply` 한다
  46. `inspect-async-auth` 면 {action: 맥락["actions"]["async-auth"]} 로 `ground`.`Apply` 한다
  47. `inspect-api-auth` 면 {action: 맥락["actions"]["api-auth"]} 로 `ground`.`Apply` 한다

- `inspect shared` 를 한다면
  1. `apps` 는 필수다
  2. `apiCount` 는 필수다
  3. `blockedOA` 는 필수다
  4. `actions` 는 필수다
  5. `tables` 는 필수다
  6. `queries` 는 필수다
  7. `blockedMO` 는 필수다
  8. `blockedPG` 는 필수다
  9. `manifest` 는 필수다
  10. `blockedMF` 는 필수다
  11. `features` 는 필수다
  12. `blockedFT` 는 필수다
  13. `cliCount` 는 필수다
  14. `serviceDocuments` 는 필수다
  15. `blockedOC` 는 필수다
  16. `blockedTG` 는 필수다
  17. `blockedYG` 는 필수다
  18. `asyncCount` 는 필수다
  19. `serverCount` 는 필수다
  20. `blockedAA` 는 필수다
  21. `apiKeys` 는 필수다
  22. 맥락["apps"] 의 각 `app` 에 대하여
    1. {action: 맥락["app"]} 로 `ground`.`Apply` 한다
  23. `inspect-across-apps` 면 {action: 맥락["actions"]["across-apps"]} 로 `ground`.`Apply` 한다
  24. `inspect-models-schema` 면 {action: 맥락["actions"]["models-schema"]} 로 `ground`.`Apply` 한다
  25. `inspect-schema-auth` 면 {action: 맥락["actions"]["schema-auth"]} 로 `ground`.`Apply` 한다
  26. `inspect-feature-auth` 면 {action: 맥락["actions"]["feature-auth"]} 로 `ground`.`Apply` 한다

  27. `inspect-cli-binaries` 면 {action: 맥락["actions"]["cli-binaries"]} 로 `ground`.`Apply` 한다
  28. `inspect-cli-server` 면 {action: 맥락["actions"]["cli-server"]} 로 `ground`.`Apply` 한다
  29. `inspect-async-routes` 면 {action: 맥락["actions"]["async-routes"]} 로 `ground`.`Apply` 한다

- `inspect rules` 를 한다면
  1. `detectors` 는 필수다
  2. `output` 는 필수다
  3. `ordered` 는 필수다
  4. 맥락["detectors"] 의 각 `detector` 에 대하여
    1. {detector: 맥락["detector"]} 로 `ground`.`Detect` 해서 {findings: 맥락["findings"]} 에 쓴다
    2. 맥락["findings"] 의 각 `finding` 에 대하여
      1. {finding: 맥락["finding"], output: 맥락["output"]} 로 `ground`.`Emit` 한다
  5. `sort-findings` 면 {output: 맥락["output"]} 로 `ground`.`Sort` 한다

- `inspect counter` 를 한다면
  1. `verdict` 는 필수다
  2. `activated` 는 필수다
  3. `excluded` 는 필수다
  4. `actions` 는 필수다
  5. `counter-prevails` 면 {action: 맥락["actions"]["emit"]} 로 `ground`.`Apply` 한다
  6. `counter-suppressed` 면 {action: 맥락["actions"]["suppress"]} 로 `ground`.`Apply` 한다

- `inspect detectors` 를 한다면
  1. `detectors` 는 필수다
  2. 맥락["detectors"] 의 각 `detector` 에 대하여
    1. {action: 맥락["detector"]} 로 `ground`.`Apply` 한다

- `inspect source` 를 한다면
  1. `generable` 는 필수다
  2. `validate` 는 필수다
  3. `source-valid` 면 {action: 맥락["validate"]} 로 `ground`.`Apply` 한다

- `inspect services` 를 한다면
  1. `documents` 는 필수다
  2. `actions` 는 필수다
  3. 맥락["documents"] 의 각 `document` 에 대하여
    1. {action: 맥락["document"]} 로 `ground`.`Apply` 한다
  4. {action: 맥락["actions"]["packageDiags"]} 로 `ground`.`Apply` 한다
  5. {action: 맥락["actions"]["sort"]} 로 `ground`.`Apply` 한다
