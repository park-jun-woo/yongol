# OATGV-001

operation document reads request or query at a name that is no parameter or request body property of its operation

Check declared inputs against their own names and reads against their operation namespace. Fold names before comparison and retain rawName for reserved spelling.

## tango:Subject

- this document is `OATGV001` of `oatg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OATGV-001 known input namespace` uses `expression`.`IsTrue` with {value: ctx["closed"]}
- `OATGV-001 declared input` uses `expression`.`IsIn` with {value: ctx["name"], list: ctx["names"]}
- `OATGV-001 reserved declaration` uses `expression`.`EqualsIgnoreCase` with {value: ctx["rawName"], target: "catalog"}
- `OATGV-001 regular read` uses `expression`.`IsNotTrue` with {value: ctx["declaration"]}
- `OATGV-001 catalog disabled` uses `expression`.`IsNotTrue` with {value: ctx["catalog"]}
- `OATGV-001 catalog read` uses `expression`.`Equals` with {value: ctx["rawName"], target: "catalog"}
- `OATGV-001 not request` uses `expression`.`NotEquals` with {value: ctx["root"], target: "request"}
- `OATGV-001 input declaration` uses `expression`.`IsTrue` with {value: ctx["declaration"]}

## tango:Cases

- in case of `OATGV-001`
  1. `OATGV-001 known input namespace` is a general rule
  2. `OATGV-001 declared input` is an except rule
  3. `OATGV-001 reserved declaration` is an except rule
  4. `OATGV-001 regular read` is an except rule
  5. `OATGV-001 catalog disabled` is an except rule
  6. `OATGV-001 catalog read` is an except rule
  7. `OATGV-001 not request` is an except rule
  8. `OATGV-001 input declaration` is an except rule
  9. don't `OATGV-001 known input namespace` when `OATGV-001 declared input`
  10. don't `OATGV-001 declared input` when `OATGV-001 reserved declaration`
  11. don't `OATGV-001 reserved declaration` when `OATGV-001 regular read`
  12. don't `OATGV-001 reserved declaration` when `OATGV-001 catalog disabled`
  13. don't `OATGV-001 known input namespace` when `OATGV-001 catalog read`
  14. don't `OATGV-001 catalog read` when `OATGV-001 not request`
  15. don't `OATGV-001 catalog read` when `OATGV-001 input declaration`
  16. don't `OATGV-001 catalog read` when `OATGV-001 catalog disabled`
